package ocs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Setup *SetupConfig
	// When true, launch the target tool with permission checks bypassed
	// (claude: --dangerously-skip-permissions, opencode: --auto,
	// codex: --dangerously-bypass-approvals-and-sandbox,
	// agy: --dangerously-skip-permissions).
	SkipPermissions bool
	// Default OpenCode settings and optional isolated wrapper targets.
	Opencode             Account
	OpencodeAccounts     []Account
	ClaudeAccounts       []Account
	DefaultClaudeAccount string
	CodexAccounts        []Account
	DefaultCodexAccount  string
	// The one Antigravity account, or nil when agy is not set up here.
	Antigravity *Account
	// Whether the config file says anything about antigravity; when it does
	// not, LoadConfig turns it on for a machine where agy has already run.
	antigravitySet bool
	// Hosts the picker offers first for Ctrl+O (push to another machine).
	MoveHosts []string
	// Per host, a shell command agb push runs there once the session has
	// arrived, e.g. to resume it in a herdr pane. See arriveCommand.
	Arrive map[string]string
	// Which models a secret conversation may use, beyond what agb decides.
	Secret SecretConfig
}

// Each tool names its isolated home with its own environment variable, so each
// keeps its own config key rather than sharing one generic name.
var homeKey = map[Source]string{
	SourceClaude: "configDir",
	SourceCodex:  "codexHome",
}

var defaultAccounts = map[Source]Account{
	SourceClaude: {Tool: SourceClaude, Name: "cc"},
	SourceCodex:  {Tool: SourceCodex, Name: "cx"},
}

func ConfigPath() string {
	if path := os.Getenv("AGB_CONFIG_PATH"); path != "" {
		return path
	}
	if path := os.Getenv("OCS_CONFIG_PATH"); path != "" {
		return path
	}
	return preferredPath(
		filepath.Join(homeDir(), ".config", "agentbridge", "config.json"),
		filepath.Join(homeDir(), ".config", "ocs", "config.json"),
	)
}

// preferredPath lets AgentBridge adopt its new name without stranding an
// existing ocs installation. New installs use the first path; an existing
// legacy file remains authoritative until the user moves it.
func preferredPath(current, legacy string) string {
	if _, err := os.Stat(current); err == nil {
		return current
	}
	if _, err := os.Stat(legacy); err == nil {
		return legacy
	}
	return current
}

func dryRunEnabled() bool {
	return os.Getenv("AGB_DRY_RUN") != "" || os.Getenv("OCS_DRY_RUN") != ""
}

// Only a real boolean sets a per-account default; anything else leaves it
// unset, so the account falls back to the global setting.
func skipPermissionsOf(entry any) *bool {
	fields, ok := entry.(map[string]any)
	if !ok {
		return nil
	}
	value, ok := fields["skipPermissions"].(bool)
	if !ok {
		return nil
	}
	return &value
}

func parseAccounts(raw any, tool Source) []Account {
	entries, _ := raw.([]any)
	seen := map[string]bool{}
	var accounts []Account

	for _, entry := range entries {
		fields, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		name, ok := fields["name"].(string)
		if !ok {
			continue
		}
		home, hasHome := fields[homeKey[tool]]
		homePath, isString := home.(string)
		if hasHome && !isString {
			continue
		}

		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true

		account := Account{Tool: tool, Name: name, SkipPermissions: skipPermissionsOf(fields)}
		if homePath != "" {
			account.Home = expandHome(homePath)
		}
		accounts = append(accounts, account)
	}

	if len(accounts) == 0 {
		return []Account{defaultAccounts[tool]}
	}
	return accounts
}

func pickDefault(accounts []Account, requested any) string {
	name, _ := requested.(string)
	name = strings.ToLower(strings.TrimSpace(name))
	for _, account := range accounts {
		if account.Name == name {
			return name
		}
	}
	return accounts[0].Name
}

func ParseConfig(raw []byte) (Config, error) {
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Config{}, err
	}
	setup, err := parseSetup(parsed["setup"])
	if err != nil {
		return Config{}, err
	}

	claude := parseAccounts(parsed["claudeAccounts"], SourceClaude)
	codex := parseAccounts(parsed["codexAccounts"], SourceCodex)
	skip, _ := parsed["skipPermissions"].(bool)
	antigravity, antigravitySet := parseAntigravityConfig(parsed["antigravity"])

	opencode := OpencodeAccount
	opencode.SkipPermissions = skipPermissionsOf(parsed["opencode"])
	var opencodeAccounts []Account
	seenOpencode := map[string]bool{"oc": true}
	entries, _ := parsed["opencodeAccounts"].([]any)
	for _, entry := range entries {
		fields, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		name, _ := fields["name"].(string)
		command, _ := fields["command"].(string)
		dbPath, _ := fields["dbPath"].(string)
		configHome, _ := fields["configHome"].(string)
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" || seenOpencode[name] || strings.TrimSpace(command) == "" || strings.TrimSpace(dbPath) == "" {
			continue
		}
		seenOpencode[name] = true
		opencodeAccounts = append(opencodeAccounts, Account{Tool: SourceOpencode, Name: name, Command: expandHome(command), DBPath: expandHome(dbPath), ConfigHome: expandHome(configHome), SkipPermissions: skipPermissionsOf(fields)})
	}

	var moveHosts []string
	if list, ok := parsed["moveHosts"].([]any); ok {
		for _, entry := range list {
			if host, ok := entry.(string); ok && strings.TrimSpace(host) != "" {
				moveHosts = append(moveHosts, strings.TrimSpace(host))
			}
		}
	}

	var arrive map[string]string
	if hooks, ok := parsed["arrive"].(map[string]any); ok {
		for host, entry := range hooks {
			if command, ok := entry.(string); ok && strings.TrimSpace(command) != "" {
				if arrive == nil {
					arrive = map[string]string{}
				}
				arrive[host] = strings.TrimSpace(command)
			}
		}
	}

	return Config{
		Setup:                setup,
		SkipPermissions:      skip,
		Opencode:             opencode,
		OpencodeAccounts:     opencodeAccounts,
		ClaudeAccounts:       claude,
		DefaultClaudeAccount: pickDefault(claude, parsed["defaultClaudeAccount"]),
		CodexAccounts:        codex,
		DefaultCodexAccount:  pickDefault(codex, parsed["defaultCodexAccount"]),
		Antigravity:          antigravity,
		antigravitySet:       antigravitySet,
		MoveHosts:            moveHosts,
		Arrive:               arrive,
		Secret:               parseSecretConfig(parsed["secret"]),
	}, nil
}

func LoadConfig() Config {
	raw, err := os.ReadFile(ConfigPath())
	config, parseErr := Config{}, err
	if err == nil {
		config, parseErr = ParseConfig(raw)
	}
	if parseErr != nil {
		config, _ = ParseConfig([]byte("{}"))
	}
	config.detectAntigravity()
	return config
}

// detectAntigravity turns agy on when the config leaves it unset and agy has
// run on this machine.
func (config *Config) detectAntigravity() {
	if !config.antigravitySet && antigravityInstalled() {
		account := AntigravityAccount
		config.Antigravity = &account
	}
}

// parseAntigravityConfig reads the "antigravity" key: false turns it off, true or an
// object (which may carry skipPermissions) turns it on. Absent, it is unset and
// LoadConfig decides from whether agy has run here.
func parseAntigravityConfig(raw any) (*Account, bool) {
	switch value := raw.(type) {
	case bool:
		if !value {
			return nil, true
		}
		account := AntigravityAccount
		return &account, true
	case map[string]any:
		account := AntigravityAccount
		account.SkipPermissions = skipPermissionsOf(value)
		return &account, true
	}
	return nil, false
}

// A tool's default account leads its group, so "the first account of this
// tool" is the configured default wherever a route lands on a tool without
// naming an account.
func defaultFirst(accounts []Account, defaultName string) []Account {
	var first, rest []Account
	for _, account := range accounts {
		if account.Name == defaultName {
			first = append(first, account)
		} else {
			rest = append(rest, account)
		}
	}
	return append(first, rest...)
}

// Targets is the one ordered list of destinations the picker cycles: OpenCode,
// then every Claude account, then every Codex account, then Antigravity.
func (config Config) Targets() []Account {
	targets := []Account{config.Opencode}
	targets = append(targets, config.OpencodeAccounts...)
	targets = append(targets, defaultFirst(config.ClaudeAccounts, config.DefaultClaudeAccount)...)
	targets = append(targets, defaultFirst(config.CodexAccounts, config.DefaultCodexAccount)...)
	if config.Antigravity != nil {
		targets = append(targets, *config.Antigravity)
	}
	return targets
}

// DefaultSkipPermissions: the CLI flag decides for this run; without one, the
// target's own setting beats the global default. Ctrl+Y in the picker
// overrides all of these.
func (config Config) DefaultSkipPermissions(cliFlag *bool, target Account) bool {
	if cliFlag != nil {
		return *cliFlag
	}
	for _, candidate := range config.Targets() {
		if candidate.Tool == target.Tool && candidate.Name == target.Name && candidate.SkipPermissions != nil {
			return *candidate.SkipPermissions
		}
	}
	return config.SkipPermissions
}

// MachineName is this machine's short host name, or AGB_MACHINE_NAME (the
// demos use it to say "laptop").
func MachineName() string {
	if name := os.Getenv("AGB_MACHINE_NAME"); name != "" {
		return name
	}
	name, _ := os.Hostname()
	name, _, _ = strings.Cut(name, ".")
	return name
}

// OtherHosts is moveHosts without this machine, so one config serves every
// machine.
func (c Config) OtherHosts() []string {
	self := MachineName()
	var hosts []string
	for _, host := range c.MoveHosts {
		if !strings.EqualFold(host, self) {
			hosts = append(hosts, host)
		}
	}
	return hosts
}
