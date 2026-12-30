// cmduse is a small, dependency-free stand-in for the official `cmduse` CLI,
// covering the one invocation used by the OpenChamber Command Code Usage
// extension: `cmduse -1 --json`.
//
// It reads the Command Code API key from the same places the official CLI does
// and calls the public billing/usage endpoints directly.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	apiBase      = "https://api.commandcode.ai"
	minEpochMs   = 1_000_000_000_000.0
	userAgent    = "cmduse/0.9.5"
	maxBodyBytes = 10 * 1024 * 1024
)

type window struct {
	Used     float64  `json:"used"`
	Cap      float64  `json:"cap"`
	Exceeded bool     `json:"exceeded"`
	ResetAt  *float64 `json:"resetAt"`
}

type creditsResp struct {
	Credits struct {
		MonthlyCredits   float64 `json:"monthlyCredits"`
		PurchasedCredits float64 `json:"purchasedCredits"`
		FreeCredits      float64 `json:"freeCredits"`
	} `json:"credits"`
	WindowLimits struct {
		FiveHour *window `json:"fiveHour"`
		Weekly   *window `json:"weekly"`
	} `json:"windowLimits"`
}

type subData struct {
	Status             string  `json:"status"`
	PlanID             string  `json:"planId"`
	CurrentPeriodStart *string `json:"currentPeriodStart"`
	CurrentPeriodEnd   *string `json:"currentPeriodEnd"`
}

type subResp struct {
	Data *subData `json:"data"`
}

type usageSummary struct {
	TotalCount     *float64 `json:"totalCount"`
	TotalCost      *float64 `json:"totalCost"`
	SuccessRate    *float64 `json:"successRate"`
	TotalTokensIn  *float64 `json:"totalTokensIn"`
	TotalTokensOut *float64 `json:"totalTokensOut"`
}

type outWindow struct {
	Used     float64  `json:"used"`
	Cap      float64  `json:"cap"`
	Exceeded bool     `json:"exceeded"`
	ResetAt  *float64 `json:"resetAt"`
}

type dashboard struct {
	Plan             string         `json:"plan"`
	Status           string         `json:"status"`
	Source           string         `json:"source"`
	PeriodEnd        any            `json:"periodEnd"`
	PeriodStart      *float64       `json:"periodStart"`
	PeriodStartAt    *float64       `json:"periodStartAt"`
	PeriodEndAt      *float64       `json:"periodEndAt"`
	MonthlyCredits   float64        `json:"monthlyCredits"`
	MonthlyCap       *float64       `json:"monthlyCap"`
	PurchasedCredits float64        `json:"purchasedCredits"`
	FreeCredits      float64        `json:"freeCredits"`
	FiveHour         *outWindow     `json:"fiveHour"`
	Weekly           *outWindow     `json:"weekly"`
	Summary          map[string]any `json:"summary"`
	Error            any            `json:"error"`
}

type errorOnly struct {
	Error string `json:"error"`
}

type nameRule struct {
	needles []string
	name    string
}

var nameRules = []nameRule{
	{[]string{"enterprise"}, "Enterprise"},
	{[]string{"provider"}, "Provider"},
	{[]string{"team"}, "Team Pro"},
	{[]string{"ultra"}, "Ultra"},
	{[]string{"max", "20"}, "Max 20x"},
	{[]string{"max"}, "Max 10x"},
	{[]string{"goat"}, "GOAT"},
	{[]string{"pro"}, "Pro"},
	{[]string{"go"}, "Go"},
}

func fp(v float64) *float64 { return &v }

var caps = map[string]*float64{
	"Enterprise": nil,
	"Provider":   nil,
	"Team Pro":   fp(40),
	"Ultra":      fp(300),
	"Max 20x":    fp(300),
	"Max 10x":    fp(150),
	"GOAT":       fp(70),
	"Pro":        fp(80),
	"Go":         fp(10),
	"Free":       nil,
}

func planName(planID string) string {
	id := strings.ToLower(planID)
	for _, rule := range nameRules {
		ok := true
		for _, needle := range rule.needles {
			if !strings.Contains(id, needle) {
				ok = false
				break
			}
		}
		if ok {
			return rule.name
		}
	}
	return "Free"
}

func plausibleReset(v *float64) *float64 {
	if v == nil || *v < minEpochMs || *v > 1e300 {
		return nil
	}
	return v
}

func readAuthFileKeys(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	var keys []string
	if entry, ok := raw["commandcode"].(map[string]any); ok {
		if key, _ := entry["key"].(string); key != "" {
			keys = append(keys, key)
		}
	}
	if entry, ok := raw["command-code"].(map[string]any); ok {
		if key, _ := entry["key"].(string); key != "" {
			keys = append(keys, key)
		}
	}
	if key, _ := raw["apiKey"].(string); key != "" {
		keys = append(keys, key)
	}
	return keys
}

func candidateKeys() []string {
	home, _ := os.UserHomeDir()
	var keys []string
	if k := strings.TrimSpace(os.Getenv("CMD_API_KEY")); k != "" {
		keys = append(keys, k)
	}
	if home != "" {
		keys = append(keys, readAuthFileKeys(filepath.Join(home, ".local", "share", "opencode", "auth.json"))...)
		keys = append(keys, readAuthFileKeys(filepath.Join(home, ".commandcode", "auth.json"))...)
	}
	seen := map[string]bool{}
	var unique []string
	for _, k := range keys {
		if !seen[k] {
			seen[k] = true
			unique = append(unique, k)
		}
	}
	return unique
}

var httpClient = &http.Client{Timeout: 15 * time.Second}

func fetchWithKey(path, key string) ([]byte, int, error) {
	req, err := http.NewRequest(http.MethodGet, apiBase+path, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return body, resp.StatusCode, nil
}

func fetch(path string, keys []string) ([]byte, error) {
	var lastErr error
	for _, key := range keys {
		body, status, err := fetchWithKey(path, key)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if status == http.StatusUnauthorized || status == http.StatusForbidden {
			continue // stale key: try the next candidate
		}
		return nil, err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no API key")
	}
	return nil, lastErr
}

func getJSON(path string, keys []string, target any) error {
	body, err := fetch(path, keys)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("invalid response from %s: %w", path, err)
	}
	return nil
}

func parseISOUTC(s string) *float64 {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02T15:04:05.999999999"} {
		if t, err := time.Parse(layout, s); err == nil {
			ms := float64(t.UnixNano()) / 1e6
			return &ms
		}
	}
	return nil
}

func mapWindow(w *window) *outWindow {
	if w == nil {
		return nil
	}
	resetAt := plausibleReset(w.ResetAt)
	if resetAt == nil {
		// A window object without a reset instant makes the OpenChamber panel
		// reject the whole payload; emit null so it shows the meter as
		// unavailable (the API returns resetAt 0 before a window starts).
		return nil
	}
	return &outWindow{Used: w.Used, Cap: w.Cap, Exceeded: w.Exceeded, ResetAt: resetAt}
}

func val(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

func emit(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		os.Exit(1)
	}
}

func fail(message string) {
	emit(errorOnly{Error: message})
}

func main() {
	for _, arg := range os.Args[1:] {
		if arg == "--help" || arg == "-h" {
			fmt.Println("cmduse compatibility shim: cmduse -1 --json")
			return
		}
	}

	keys := candidateKeys()
	if len(keys) == 0 {
		fail("no API key; run cmd login")
		return
	}

	var subs subResp
	if err := getJSON("/alpha/billing/subscriptions", keys, &subs); err != nil {
		fail("Command Code subscriptions unavailable")
		return
	}
	sub := subData{Status: "none", PlanID: "free"}
	if subs.Data != nil {
		sub = *subs.Data
	}

	var credits creditsResp
	if err := getJSON("/alpha/billing/credits", keys, &credits); err != nil {
		fail("Command Code credits unavailable")
		return
	}

	var summary usageSummary
	if err := getJSON("/alpha/usage/summary", keys, &summary); err != nil {
		fail("Command Code usage summary unavailable")
		return
	}

	plan := planName(sub.PlanID)
	d := dashboard{
		Plan:             plan,
		Status:           sub.Status,
		Source:           "api",
		MonthlyCredits:   credits.Credits.MonthlyCredits,
		MonthlyCap:       caps[plan],
		PurchasedCredits: credits.Credits.PurchasedCredits,
		FreeCredits:      credits.Credits.FreeCredits,
		FiveHour:         mapWindow(credits.WindowLimits.FiveHour),
		Weekly:           mapWindow(credits.WindowLimits.Weekly),
		Summary: map[string]any{
			"requests":    val(summary.TotalCount),
			"cost":        val(summary.TotalCost),
			"tokensIn":    val(summary.TotalTokensIn),
			"tokensOut":   val(summary.TotalTokensOut),
			"successRate": val(summary.SuccessRate),
		},
	}
	if sub.CurrentPeriodStart != nil {
		d.PeriodStart = parseISOUTC(*sub.CurrentPeriodStart)
		d.PeriodStartAt = d.PeriodStart
	}
	if sub.CurrentPeriodEnd != nil {
		end := *sub.CurrentPeriodEnd
		if len(end) >= 10 {
			d.PeriodEnd = end[:10]
		}
		d.PeriodEndAt = parseISOUTC(end)
	}
	emit(d)
}
