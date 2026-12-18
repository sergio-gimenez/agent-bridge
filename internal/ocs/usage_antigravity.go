package ocs

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// agy groups its models (its own Gemini models, then Claude and GPT), and
// every group has its own weekly and 5-hour limit. agb reports one group:
// the one holding the model agy starts with, since that is what a
// conversation launched from agb runs on.

type antigravityUsageBucket struct {
	ID     string `json:"id"`
	Window string `json:"window"`
	// agy omits the fraction when it is zero, so a missing one is an
	// exhausted bucket, not an unknown one.
	RemainingFraction *float64 `json:"remaining_fraction"`
	ResetTime         string   `json:"reset_time"`
	Disabled          bool     `json:"disabled"`
}

type antigravityUsageGroup struct {
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	Buckets     []antigravityUsageBucket `json:"buckets"`
}

type antigravityUsageResponse struct {
	Status  string `json:"status"`
	Command struct {
		Name string `json:"name"`
		Data struct {
			Groups []antigravityUsageGroup `json:"groups"`
			// agy leaves banked resets out when there are none. Their shape is
			// not documented, so antigravityBankedResets reads it loosely.
			BankedResets json.RawMessage `json:"banked_resets"`
		} `json:"data"`
	} `json:"command"`
}

func antigravityWindowName(window string) (string, int64) {
	switch strings.ToLower(window) {
	case "5h", "five_hour":
		return "5h", 300
	case "weekly", "7d", "seven_day":
		return "7d", 7 * 24 * 60
	}
	return window, 0
}

// antigravityModel is the model agy starts with, from its settings.json, as
// "Gemini 4 Neon" without the "(High)" effort suffix.
func antigravityModel(account *Account) string {
	raw, err := os.ReadFile(filepath.Join(antigravityHome(account), "settings.json"))
	if err != nil {
		return ""
	}
	var settings struct {
		Model string `json:"model"`
	}
	if json.Unmarshal(raw, &settings) != nil {
		return ""
	}
	model := strings.TrimSpace(settings.Model)
	if open := strings.LastIndex(model, " ("); open > 0 && strings.HasSuffix(model, ")") {
		model = model[:open]
	}
	return model
}

// antigravityGroup is the group that lists model in its description, or the
// first group when the model is unset or listed nowhere.
func antigravityGroup(groups []antigravityUsageGroup, model string) *antigravityUsageGroup {
	if len(groups) == 0 {
		return nil
	}
	if model != "" {
		for i := range groups {
			if strings.Contains(strings.ToLower(groups[i].Description), strings.ToLower(model)) {
				return &groups[i]
			}
		}
	}
	return &groups[0]
}

// antigravityBankedResets counts banked resets in whichever shape agy sends:
// a number, an object with a count, or a list of resets that may each carry
// how many remain.
func antigravityBankedResets(raw json.RawMessage) *int64 {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	countIn := func(fields map[string]json.RawMessage, names ...string) (int64, bool) {
		for _, name := range names {
			var value float64
			if field, ok := fields[name]; ok && json.Unmarshal(field, &value) == nil {
				return int64(value), true
			}
		}
		return 0, false
	}
	var number float64
	if json.Unmarshal(raw, &number) == nil {
		count := int64(number)
		return &count
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(raw, &object) == nil {
		if count, ok := countIn(object, "total_remaining", "remaining_count", "count", "claimable_count",
			"TotalRemaining", "RemainingCount", "Count"); ok {
			return &count
		}
		return nil
	}
	var list []map[string]json.RawMessage
	if json.Unmarshal(raw, &list) != nil {
		return nil
	}
	var total int64
	for _, reset := range list {
		if count, ok := countIn(reset, "remaining_count", "RemainingCount", "count", "Count"); ok {
			total += count
		} else {
			total++
		}
	}
	return &total
}

func decodeAntigravityUsage(raw []byte, model string, now time.Time) (AccountUsage, error) {
	var payload antigravityUsageResponse
	if err := json.Unmarshal(raw, &payload); err != nil {
		return AccountUsage{}, err
	}
	if payload.Status != "SUCCESS" {
		return AccountUsage{}, fmt.Errorf("agy usage status %q", payload.Status)
	}
	usage := AccountUsage{Status: UsageAvailable, ObservedAt: now.UTC().Format(time.RFC3339),
		ResetCredits: antigravityBankedResets(payload.Command.Data.BankedResets)}
	group := antigravityGroup(payload.Command.Data.Groups, model)
	if group == nil {
		return AccountUsage{}, fmt.Errorf("agy usage returned no quota groups")
	}
	for _, bucket := range group.Buckets {
		if bucket.Disabled {
			continue
		}
		remaining := 0.0
		if bucket.RemainingFraction != nil {
			remaining = *bucket.RemainingFraction
		}
		window := UsageWindow{UsedPercent: clampPercent(100 - remaining*100)}
		window.Name, window.DurationMinutes = antigravityWindowName(bucket.Window)
		if reset, err := time.Parse(time.RFC3339, bucket.ResetTime); err == nil {
			window.ResetsAt = reset.UTC().Format(time.RFC3339)
		}
		if window.UsedPercent >= 100 && !window.resetBy(now) {
			usage.Status = UsageBlocked
		}
		usage.Windows = append(usage.Windows, window)
	}
	if len(usage.Windows) == 0 {
		return AccountUsage{}, fmt.Errorf("agy usage returned no limit windows")
	}
	// agy lists the weekly limit first; the other tools lead with 5h.
	sort.SliceStable(usage.Windows, func(i, j int) bool {
		return usage.Windows[i].DurationMinutes < usage.Windows[j].DurationMinutes
	})
	return usage, nil
}

// probeAntigravityUsage runs `agy usage --json`, which starts agy's language
// server, asks Google for the account's quota and exits in a few seconds.
func probeAntigravityUsage(ctx context.Context, account Account) (AccountUsage, error) {
	// agy opens its working directory as a workspace and watches its files,
	// so it gets an empty one rather than a project or the home directory.
	workspace, err := os.MkdirTemp("", "agb-agy-usage-")
	if err != nil {
		return AccountUsage{}, err
	}
	defer os.RemoveAll(workspace)
	command := exec.CommandContext(ctx, "agy", "usage", "--json")
	command.Dir = workspace
	// Same reason as the Codex probe: Herdr must not see agy in the
	// picker pane's foreground process group. The group also lets a timeout
	// stop the language server agy starts, not just agy.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	command.WaitDelay = 2 * time.Second
	raw, err := command.Output()
	if err != nil && len(raw) == 0 {
		return AccountUsage{}, err
	}
	return decodeAntigravityUsage(raw, antigravityModel(&account), time.Now())
}
