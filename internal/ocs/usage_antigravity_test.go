package ocs

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// antigravityUsageJSON is `agy usage --json` as agy 1.5.30 prints it, trimmed.
const antigravityUsageJSON = `{
	"conversation_id": "", "status": "SUCCESS",
	"command": {"name": "usage", "data": {
		"description": "Within each group, models share a weekly limit and a 5-hour limit.",
		"groups": [
			{"name": "Gemini Models",
			 "description": "Models within this group: Gemini 4 Neon, Gemini 4 Carbon",
			 "buckets": [
				{"id": "gemini-weekly", "window": "weekly", "remaining_fraction": 0.25, "reset_time": "2026-12-15T22:07:33Z"},
				{"id": "gemini-5h", "window": "5h", "remaining_fraction": 1, "reset_time": "2026-12-13T22:32:49Z"}]},
			{"name": "Claude and GPT models",
			 "description": "Models within this group: Claude Opus 5.5, Claude Sonnet 5.5",
			 "buckets": [
				{"id": "3p-weekly", "window": "weekly", "reset_time": "2026-12-16T10:00:00Z"},
				{"id": "3p-5h", "window": "5h", "remaining_fraction": 1}]}
		]%s
	}}
}`

var antigravityNow = time.Date(2026, 12, 13, 18, 0, 0, 0, time.UTC)

func TestDecodeAntigravityUsagePicksTheModelsGroup(t *testing.T) {
	raw := []byte(fmt.Sprintf(antigravityUsageJSON, ""))
	usage, err := decodeAntigravityUsage(raw, "Gemini 4 Neon", antigravityNow)
	if err != nil || usage.Status != UsageAvailable || len(usage.Windows) != 2 {
		t.Fatalf("usage = %+v, err = %v", usage, err)
	}
	if usage.Windows[0].Name != "5h" || usage.Windows[1].Name != "7d" || usage.Windows[1].UsedPercent != 75 ||
		usage.Windows[1].ResetsAt != "2026-12-15T22:07:33Z" {
		t.Fatalf("windows = %+v", usage.Windows)
	}
	if usage.ResetCredits != nil {
		t.Fatalf("reset credits = %d, want nil when agy omits them", *usage.ResetCredits)
	}

	// agy drops remaining_fraction when it is zero: that bucket is spent.
	usage, err = decodeAntigravityUsage(raw, "Claude Opus 5.5", antigravityNow)
	if err != nil || usage.Status != UsageBlocked || usage.Windows[1].UsedPercent != 100 {
		t.Fatalf("Claude group usage = %+v, err = %v", usage, err)
	}

	// An unknown or unset model falls back to agy's own first group.
	if usage, _ := decodeAntigravityUsage(raw, "", antigravityNow); usage.Windows[1].UsedPercent != 75 {
		t.Fatalf("fallback group windows = %+v", usage.Windows)
	}
}

func TestDecodeAntigravityUsageRejectsFailures(t *testing.T) {
	for _, raw := range []string{
		`{"status": "ERROR", "command": {"data": {"groups": []}}}`,
		`{"status": "SUCCESS", "command": {"data": {"groups": []}}}`,
		`not json`,
	} {
		if usage, err := decodeAntigravityUsage([]byte(raw), "", antigravityNow); err == nil {
			t.Errorf("%s decoded as %+v", raw, usage)
		}
	}
}

func TestAntigravityBankedResetShapes(t *testing.T) {
	for raw, want := range map[string]int64{
		`2`: 2,
		`{"total_remaining": 3, "claimable_count": 1}`: 3,
		`[{"reset_id": "a"}, {"reset_id": "b"}]`:       2,
		`[{"reset_id": "a", "remaining_count": 2}]`:    2,
		`[]`: 0,
	} {
		got := antigravityBankedResets(json.RawMessage(raw))
		if got == nil || *got != want {
			t.Errorf("antigravityBankedResets(%s) = %v, want %d", raw, got, want)
		}
	}
	if got := antigravityBankedResets(nil); got != nil {
		t.Errorf("missing banked resets = %d, want nil", *got)
	}
	raw := []byte(fmt.Sprintf(antigravityUsageJSON, `, "banked_resets": [{"reset_id": "a", "claimable": true}]`))
	usage, err := decodeAntigravityUsage(raw, "", antigravityNow)
	if err != nil || usage.ResetCredits == nil || *usage.ResetCredits != 1 {
		t.Fatalf("usage = %+v, err = %v", usage, err)
	}
}

func TestAntigravityModelDropsEffort(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(`{"model": "Gemini 4 Neon (High)"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := antigravityModel(&Account{Tool: SourceAntigravity, Home: home}); got != "Gemini 4 Neon" {
		t.Fatalf("model = %q", got)
	}
}

// The probe runs in its own process group, like the Codex one, and in an
// empty working directory that it removes afterwards.
func TestAntigravityUsageProbeRunsApart(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record")
	payload := strings.ReplaceAll(fmt.Sprintf(antigravityUsageJSON, ""), "\n", " ")
	stub := "#!/bin/sh\n{ ps -o pgid= -p $$ | tr -d ' '; pwd; ls -A | wc -l | tr -d ' '; } > \"$AGB_TEST_RECORD\"\n" +
		"cat <<'JSON'\n" + payload + "\nJSON\n"
	if err := os.WriteFile(filepath.Join(dir, "agy"), []byte(stub), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("AGB_TEST_RECORD", record)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	usage, err := probeAntigravityUsage(ctx, Account{Tool: SourceAntigravity, Home: t.TempDir()})
	if err != nil || len(usage.Windows) != 2 {
		t.Fatalf("usage = %+v, err = %v", usage, err)
	}
	raw, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Fields(string(raw))
	if len(lines) != 3 {
		t.Fatalf("record = %q", raw)
	}
	if lines[0] == fmt.Sprint(syscall.Getpgrp()) {
		t.Fatal("agy probe ran in agb's process group")
	}
	if lines[2] != "0" {
		t.Fatalf("agy ran in a non-empty directory %s", lines[1])
	}
	if _, err := os.Stat(lines[1]); !os.IsNotExist(err) {
		t.Fatalf("probe left its working directory %s behind", lines[1])
	}
}

// A hung agy is stopped at the deadline, with whatever it started.
func TestAntigravityUsageProbeStopsAtDeadline(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "agy"), []byte("#!/bin/sh\nsleep 30 &\nsleep 30\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	started := time.Now()
	if _, err := probeAntigravityUsage(ctx, Account{Tool: SourceAntigravity}); err == nil {
		t.Fatal("hung probe returned no error")
	}
	if waited := time.Since(started); waited > 3*time.Second {
		t.Fatalf("probe took %s to give up", waited)
	}
}
