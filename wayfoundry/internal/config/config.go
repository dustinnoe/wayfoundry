// Package config implements strict Wayfoundry 0.1 YAML configuration parsing,
// schema validation, environment overlay merging, canonical configuration digest,
// and authorization/approval policy evaluation per WF-CONFIG-001..010 and WF-SECURITY-001..006.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
)

// Default runtime limits (WF-LIMIT-001..006).
const (
	DefaultWallClockMS  int64 = 15 * 60 * 1000 // 15 minutes
	MaxWallClockMS      int64 = 24 * 60 * 60 * 1000
	DefaultTransitions  int64 = 256
	MaxTransitions      int64 = 10000
	DefaultModelCalls   int64 = 32
	MaxModelCalls       int64 = 1000
	DefaultToolCalls    int64 = 64
	MaxToolCalls        int64 = 2000
	DefaultConcurrency  int64 = 4
	MaxConcurrency      int64 = 64
	DefaultRetries      int64 = 32
	MaxRetries          int64 = 1000
	DefaultStateBytes   int64 = 1024 * 1024 // 1 MiB
	MinStateBytes       int64 = 1024
	MaxStateBytes       int64 = 16 * 1024 * 1024 // 16 MiB
	MaxInlineValueBytes int64 = 1024 * 1024
	MaxCollectionItems  int64 = 256
	MaxEventDataBytes   int64 = 256 * 1024

	DefaultSQLitePath       = "var/wayfoundry/runtime.db"
	DefaultArtifactsRoot    = "var/wayfoundry/artifacts"
	DefaultLeaseTTLMS       = int64(30 * 1000)
	DefaultHeartbeatMS      = int64(10 * 1000)
	DefaultPollIntervalMS   = int64(500)
	DefaultPostgresMaxConns = 16
)

// ApplicationConfig models config/application.yaml.
type ApplicationConfig struct {
	SchemaVersion      string                   `yaml:"schema_version" json:"schema_version"`
	ApplicationID      string                   `yaml:"application_id" json:"application_id"`
	RuntimeSpecVersion string                   `yaml:"runtime_spec_version" json:"runtime_spec_version"`
	Durability         string                   `yaml:"durability,omitempty" json:"durability,omitempty"`
	OutagePolicy       string                   `yaml:"outage_policy,omitempty" json:"outage_policy,omitempty"`
	Limits             *LimitsConfig            `yaml:"limits,omitempty" json:"limits,omitempty"`
	Storage            *StorageConfig           `yaml:"storage,omitempty" json:"storage,omitempty"`
	Adapters           map[string]AdapterConfig `yaml:"adapters,omitempty" json:"adapters,omitempty"`
	ModelProviders     map[string]AdapterConfig `yaml:"model_providers,omitempty" json:"model_providers,omitempty"`
}

// LimitsConfig models the limits block in application/environment YAML.
type LimitsConfig struct {
	WallClock   string `yaml:"wall_clock,omitempty" json:"wall_clock,omitempty"`
	Transitions *int64 `yaml:"transitions,omitempty" json:"transitions,omitempty"`
	ModelCalls  *int64 `yaml:"model_calls,omitempty" json:"model_calls,omitempty"`
	ToolCalls   *int64 `yaml:"tool_calls,omitempty" json:"tool_calls,omitempty"`
	Concurrency *int64 `yaml:"concurrency,omitempty" json:"concurrency,omitempty"`
	Retries     *int64 `yaml:"retries,omitempty" json:"retries,omitempty"`
	StateBytes  *int64 `yaml:"state_bytes,omitempty" json:"state_bytes,omitempty"`
}

// ResolvedLimits holds concrete finite limits after defaults & overlays.
type ResolvedLimits struct {
	WallClockMS int64 `json:"wall_clock_ms"`
	Transitions int64 `json:"transitions"`
	ModelCalls  int64 `json:"model_calls"`
	ToolCalls   int64 `json:"tool_calls"`
	Retries     int64 `json:"retries"`
	Concurrency int64 `json:"concurrency"`
	StateBytes  int64 `json:"state_bytes"`
}

// StorageConfig models durable L2 (SQLite + filesystem) and L3 (PostgreSQL) storage settings.
type StorageConfig struct {
	Metadata  MetadataStorageConfig  `yaml:"metadata" json:"metadata"`
	Artifacts ArtifactsStorageConfig `yaml:"artifacts" json:"artifacts"`
}

// MetadataStorageConfig configures either local SQLite (L2) or PostgreSQL (L3) metadata storage.
type MetadataStorageConfig struct {
	Kind              string `yaml:"kind" json:"kind"`
	Path              string `yaml:"path,omitempty" json:"path,omitempty"`
	DSNSecret         string `yaml:"dsn_secret,omitempty" json:"dsn_secret,omitempty"`
	Schema            string `yaml:"schema,omitempty" json:"schema,omitempty"`
	MaxOpenConns      int    `yaml:"max_open_conns,omitempty" json:"max_open_conns,omitempty"`
	LeaseTTL          string `yaml:"lease_ttl,omitempty" json:"lease_ttl,omitempty"`
	HeartbeatInterval string `yaml:"heartbeat_interval,omitempty" json:"heartbeat_interval,omitempty"`
	PollInterval      string `yaml:"poll_interval,omitempty" json:"poll_interval,omitempty"`
}

// SQLiteMetadataConfig is a backward-compatible alias for MetadataStorageConfig.
type SQLiteMetadataConfig = MetadataStorageConfig

// ArtifactsStorageConfig configures either filesystem or PostgreSQL content-addressed artifact storage.
type ArtifactsStorageConfig struct {
	Kind string `yaml:"kind" json:"kind"`
	Root string `yaml:"root,omitempty" json:"root,omitempty"`
}

// FilesystemArtifactsConfig is a backward-compatible alias for ArtifactsStorageConfig.
type FilesystemArtifactsConfig = ArtifactsStorageConfig

// EffectiveLeaseTimings returns validated L3 lease TTL, heartbeat interval, and worker poll interval.
func (m MetadataStorageConfig) EffectiveLeaseTimings() (leaseTTL, heartbeat, poll time.Duration) {
	leaseTTL = time.Duration(DefaultLeaseTTLMS) * time.Millisecond
	heartbeat = time.Duration(DefaultHeartbeatMS) * time.Millisecond
	poll = time.Duration(DefaultPollIntervalMS) * time.Millisecond
	if ms, err := ParseDuration(m.LeaseTTL); err == nil && ms > 0 {
		leaseTTL = time.Duration(ms) * time.Millisecond
	}
	if ms, err := ParseDuration(m.HeartbeatInterval); err == nil && ms > 0 {
		heartbeat = time.Duration(ms) * time.Millisecond
	} else {
		heartbeat = leaseTTL / 3
		if heartbeat < time.Second {
			heartbeat = time.Second
		}
	}
	if ms, err := ParseDuration(m.PollInterval); err == nil && ms > 0 {
		poll = time.Duration(ms) * time.Millisecond
	}
	return leaseTTL, heartbeat, poll
}

// AdapterConfig models external adapter/provider configuration.
type AdapterConfig struct {
	Driver                  string `yaml:"driver,omitempty" json:"driver,omitempty"`
	Endpoint                string `yaml:"endpoint,omitempty" json:"endpoint,omitempty"`
	AllowInsecureConnection bool   `yaml:"allow_insecure_connection,omitempty" json:"allow_insecure_connection,omitempty"`
	Credential              string `yaml:"credential,omitempty" json:"credential,omitempty"`
	Timeout                 string `yaml:"timeout,omitempty" json:"timeout,omitempty"`
}

// EnvironmentConfig models config/environments/<env>.yaml.
type EnvironmentConfig struct {
	SchemaVersion         string                   `yaml:"schema_version" json:"schema_version"`
	Durability            string                   `yaml:"durability,omitempty" json:"durability,omitempty"`
	OutagePolicy          string                   `yaml:"outage_policy,omitempty" json:"outage_policy,omitempty"`
	Limits                *LimitsConfig            `yaml:"limits,omitempty" json:"limits,omitempty"`
	Storage               *StorageConfig           `yaml:"storage,omitempty" json:"storage,omitempty"`
	Adapters              map[string]AdapterConfig `yaml:"adapters,omitempty" json:"adapters,omitempty"`
	ModelProviders        map[string]AdapterConfig `yaml:"model_providers,omitempty" json:"model_providers,omitempty"`
	DisabledModelProfiles []string                 `yaml:"disabled_model_profiles,omitempty" json:"disabled_model_profiles,omitempty"`
	RequireApprovalFor    []string                 `yaml:"require_approval_for,omitempty" json:"require_approval_for,omitempty"`
}

// ModelsConfig models config/models.yaml.
type ModelsConfig struct {
	SchemaVersion string                  `yaml:"schema_version" json:"schema_version"`
	Profiles      map[string]ModelProfile `yaml:"profiles" json:"profiles"`
}

// ModelProfile models one named profile in config/models.yaml.
type ModelProfile struct {
	Provider              string           `yaml:"provider" json:"provider"`
	Model                 string           `yaml:"model" json:"model"`
	Parameters            *ModelParameters `yaml:"parameters,omitempty" json:"parameters,omitempty"`
	Timeout               string           `yaml:"timeout" json:"timeout"`
	RetryCeiling          int64            `yaml:"retry_ceiling" json:"retry_ceiling"`
	TokenCeiling          int64            `yaml:"token_ceiling" json:"token_ceiling"`
	CostCeilingMicrounits int64            `yaml:"cost_ceiling_microunits" json:"cost_ceiling_microunits"`
	ResponseContract      string           `yaml:"response_contract" json:"response_contract"`
	OutagePolicy          string           `yaml:"outage_policy,omitempty" json:"outage_policy,omitempty"`
}

// ModelParameters models the closed parameter object in models.yaml.
type ModelParameters struct {
	Temperature     *float64 `yaml:"temperature,omitempty" json:"temperature,omitempty"`
	TopP            *float64 `yaml:"top_p,omitempty" json:"top_p,omitempty"`
	MaxOutputTokens *int64   `yaml:"max_output_tokens,omitempty" json:"max_output_tokens,omitempty"`
	Seed            *int64   `yaml:"seed,omitempty" json:"seed,omitempty"`
}

// PoliciesConfig models config/policies.yaml.
type PoliciesConfig struct {
	SchemaVersion string              `yaml:"schema_version" json:"schema_version"`
	Authorization AuthorizationPolicy `yaml:"authorization" json:"authorization"`
	Approval      ApprovalPolicy      `yaml:"approval" json:"approval"`
}

type AuthorizationPolicy struct {
	Default string               `yaml:"default" json:"default"`
	Grants  []AuthorizationGrant `yaml:"grants" json:"grants"`
}

type AuthorizationGrant struct {
	RuleID         string   `yaml:"rule_id" json:"rule_id"`
	PrincipalClass string   `yaml:"principal_class" json:"principal_class"`
	Graphs         []string `yaml:"graphs" json:"graphs"`
	Tools          []string `yaml:"tools" json:"tools"`
	Effects        []string `yaml:"effects" json:"effects"`
	Scopes         []string `yaml:"scopes" json:"scopes"`
	Environments   []string `yaml:"environments" json:"environments"`
	Actions        []string `yaml:"actions" json:"actions"`
}

type ApprovalPolicy struct {
	Default string         `yaml:"default" json:"default"`
	Rules   []ApprovalRule `yaml:"rules" json:"rules"`
}

type ApprovalRule struct {
	RuleID                  string   `yaml:"rule_id" json:"rule_id"`
	RequesterPrincipalClass string   `yaml:"requester_principal_class" json:"requester_principal_class"`
	DeciderPrincipalClasses []string `yaml:"decider_principal_classes,omitempty" json:"decider_principal_classes,omitempty"`
	Graph                   string   `yaml:"graph" json:"graph"`
	Tool                    string   `yaml:"tool" json:"tool"`
	Effects                 []string `yaml:"effects" json:"effects"`
	Scope                   string   `yaml:"scope" json:"scope"`
	Environment             string   `yaml:"environment" json:"environment"`
	Action                  string   `yaml:"action" json:"action"`
	Definition              string   `yaml:"definition" json:"definition"`
	Decision                string   `yaml:"decision" json:"decision"`
	Validity                string   `yaml:"validity" json:"validity"`
	SelfApproval            bool     `yaml:"self_approval" json:"self_approval"`
}

// Resolved holds the complete validated, merged configuration and canonical digests.
type Resolved struct {
	Environment           string
	Application           ApplicationConfig
	Limits                ResolvedLimits
	Durability            string
	OutagePolicy          string
	Storage               *StorageConfig
	Models                *ModelsConfig
	Policies              *PoliciesConfig
	HasExplicitPolicies   bool
	DisabledModelProfiles map[string]bool
	RequireApprovalFor    map[string]bool
	ConfigurationDigest   string
	PolicyDigest          string
}

var (
	appIDRe       = regexp.MustCompile(`^[a-z][a-z0-9]*(?:_[a-z0-9]+)*$`)
	envNameRe     = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	durationRe    = regexp.MustCompile(`^([1-9][0-9]*)(ms|s|m|h)$`)
	secretRefRe   = regexp.MustCompile(`^secret://[A-Za-z0-9][A-Za-z0-9._/-]{0,239}$`)
	relPathSegRe  = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	ruleIDRe      = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,127}$`)
	profileNameRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	providerModRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]{0,127}$`)
	httpsEndptRe  = regexp.MustCompile(`^https://[A-Za-z0-9.-]+(?::[1-9][0-9]{0,4})?(?:/[A-Za-z0-9._~!$&'()*+,;=:@%/-]*)?$`)
	httpEndptRe   = regexp.MustCompile(`^http://[A-Za-z0-9.-]+(?::[1-9][0-9]{0,4})?(?:/[A-Za-z0-9._~!$&'()*+,;=:@%/-]*)?$`)
	pgSchemaRe    = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)
	policyScopeRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}:(?:\*|(?:[A-Za-z0-9._~-]|%[0-9A-F]{2})+)(?:/(?:\*|(?:[A-Za-z0-9._~-]|%[0-9A-F]{2})+))*$`)
)

// ParseDuration parses a Wayfoundry duration string (WF-CONVENTION-015) into milliseconds.
func ParseDuration(s string) (int64, error) {
	m := durationRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("invalid duration %q: must match ^[1-9][0-9]*(ms|s|m|h)$", s)
	}
	n, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("duration overflow %q", s)
	}
	switch m[2] {
	case "ms":
		return n, nil
	case "s":
		return n * 1000, nil
	case "m":
		return n * 60 * 1000, nil
	case "h":
		return n * 60 * 60 * 1000, nil
	default:
		return 0, fmt.Errorf("unsupported duration unit in %q", s)
	}
}

// ValidateRelativePath enforces WF-CONVENTION-014 (slash-separated, repo-relative, no . or .., no backslashes or drive letters).
func ValidateRelativePath(p string) error {
	if p == "" || len(p) > 1024 {
		return fmt.Errorf("invalid relative path length")
	}
	if strings.Contains(p, `\`) || strings.HasPrefix(p, "/") || strings.Contains(p, ":") {
		return fmt.Errorf("path %q must be slash-separated and repository-relative", p)
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." || !relPathSegRe.MatchString(seg) {
			return fmt.Errorf("path %q contains illegal segment %q", p, seg)
		}
	}
	return nil
}

// DecodeStrictYAML parses YAML enforcing WF-CONFIG-003 and WF-CONVENTION-013:
// rejects duplicate keys, anchors, aliases, merge keys (<<), custom tags, and unknown fields.
func DecodeStrictYAML(raw []byte, dst any) error {
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("YAML parse error: %w", err)
	}
	if doc.Kind == 0 {
		return errors.New("empty YAML document")
	}
	if err := validateYAMLNode(&doc); err != nil {
		return err
	}
	dec := yaml.NewDecoder(strings.NewReader(string(raw)))
	dec.KnownFields(true)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("YAML schema decode error: %w", err)
	}
	return nil
}

func validateYAMLNode(n *yaml.Node) error {
	if n == nil {
		return nil
	}
	if n.Anchor != "" {
		return fmt.Errorf("YAML anchors are forbidden (line %d)", n.Line)
	}
	if n.Kind == yaml.AliasNode {
		return fmt.Errorf("YAML aliases are forbidden (line %d)", n.Line)
	}
	if n.Tag != "" && !strings.HasPrefix(n.Tag, "!!") {
		return fmt.Errorf("custom YAML tag %q is forbidden (line %d)", n.Tag, n.Line)
	}
	if n.Tag == "!!merge" {
		return fmt.Errorf("YAML merge keys are forbidden (line %d)", n.Line)
	}
	if n.Kind == yaml.MappingNode {
		seen := make(map[string]bool, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			v := n.Content[i+1]
			if k.Value == "<<" {
				return fmt.Errorf("YAML merge key '<<' is forbidden (line %d)", k.Line)
			}
			if seen[k.Value] {
				return fmt.Errorf("duplicate YAML key %q (line %d)", k.Value, k.Line)
			}
			seen[k.Value] = true
			if err := validateYAMLNode(k); err != nil {
				return err
			}
			if err := validateYAMLNode(v); err != nil {
				return err
			}
		}
		return nil
	}
	for _, c := range n.Content {
		if err := validateYAMLNode(c); err != nil {
			return err
		}
	}
	return nil
}

// LoadOptions specifies runtime flags and environment for configuration loading.
type LoadOptions struct {
	RepoRoot     string
	Environment  string // trusted flag override; falls back to WAYFOUNDRY_ENV then "development"
	IsProduction bool
	Durability   string // optional trusted flag override
}

// Load reads, validates, merges, and hashes configuration files under repoRoot/config (WF-CONFIG-001..008).
func Load(opts LoadOptions) (*Resolved, error) {
	env := opts.Environment
	if env == "" {
		env = os.Getenv("WAYFOUNDRY_ENV")
	}
	if env == "" {
		if opts.IsProduction {
			return nil, errors.New("WF-CONFIG-002: production requires explicit --environment or WAYFOUNDRY_ENV")
		}
		env = "development"
	}
	if !envNameRe.MatchString(env) {
		return nil, fmt.Errorf("invalid environment name %q", env)
	}

	appPath := filepath.Join(opts.RepoRoot, "config", "application.yaml")
	appRaw, err := os.ReadFile(appPath)
	if err != nil {
		return nil, fmt.Errorf("read config/application.yaml: %w", err)
	}
	var app ApplicationConfig
	if err := DecodeStrictYAML(appRaw, &app); err != nil {
		return nil, fmt.Errorf("config/application.yaml: %w", err)
	}
	if err := validateApplicationConfig(&app, false); err != nil {
		return nil, fmt.Errorf("config/application.yaml: %w", err)
	}

	// Optional environment overlay
	var envCfg *EnvironmentConfig
	envPath := filepath.Join(opts.RepoRoot, "config", "environments", env+".yaml")
	if envRaw, err := os.ReadFile(envPath); err == nil {
		var ec EnvironmentConfig
		if err := DecodeStrictYAML(envRaw, &ec); err != nil {
			return nil, fmt.Errorf("config/environments/%s.yaml: %w", env, err)
		}
		if err := validateEnvironmentConfig(&ec, opts.IsProduction || env == "production"); err != nil {
			return nil, fmt.Errorf("config/environments/%s.yaml: %w", env, err)
		}
		envCfg = &ec
		applyEnvironmentOverlay(&app, &ec)
		if err := validateApplicationConfig(&app, opts.IsProduction || env == "production"); err != nil {
			return nil, fmt.Errorf("merged configuration: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read config/environments/%s.yaml: %w", env, err)
	} else if opts.IsProduction || env == "production" {
		if err := validateApplicationConfig(&app, true); err != nil {
			return nil, fmt.Errorf("config/application.yaml: %w", err)
		}
	}

	origDurability := app.Durability
	if opts.Durability != "" {
		if opts.Durability != "L1" && opts.Durability != "L2" && opts.Durability != "L3" {
			return nil, fmt.Errorf("invalid durability flag %q", opts.Durability)
		}
		app.Durability = opts.Durability
		if opts.Durability == "L1" {
			app.Storage = nil
		}
	}

	durability := app.Durability
	if durability == "" {
		durability = "L2"
	}
	var storage *StorageConfig
	switch durability {
	case "L1":
		if app.Storage != nil {
			return nil, errors.New("WF-CONFIG-008: storage must be absent when durability is L1")
		}
	case "L3":
		if app.Storage == nil {
			return nil, errors.New("WF-CONFIG-008: storage with postgres metadata is required when durability is L3")
		}
		cp := *app.Storage
		if err := validateStorageForDurability("L3", &cp); err != nil {
			return nil, err
		}
		storage = &cp
	default:
		if app.Storage != nil {
			cp := *app.Storage
			if err := validateStorageForDurability("L2", &cp); err != nil {
				return nil, err
			}
			storage = &cp
		} else {
			storage = &StorageConfig{
				Metadata:  MetadataStorageConfig{Kind: "sqlite", Path: DefaultSQLitePath},
				Artifacts: ArtifactsStorageConfig{Kind: "filesystem", Root: DefaultArtifactsRoot},
			}
		}
	}

	limits, err := resolveLimits(app.Limits)
	if err != nil {
		return nil, err
	}

	// Optional models.yaml
	var models *ModelsConfig
	modelsPath := filepath.Join(opts.RepoRoot, "config", "models.yaml")
	if raw, err := os.ReadFile(modelsPath); err == nil {
		var mc ModelsConfig
		if err := DecodeStrictYAML(raw, &mc); err != nil {
			return nil, fmt.Errorf("config/models.yaml: %w", err)
		}
		if err := validateModelsConfig(&mc); err != nil {
			return nil, fmt.Errorf("config/models.yaml: %w", err)
		}
		models = &mc
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read config/models.yaml: %w", err)
	}

	// Optional policies.yaml (required in production per WF-SECURITY-002)
	var policies *PoliciesConfig
	hasExplicitPolicies := false
	policiesPath := filepath.Join(opts.RepoRoot, "config", "policies.yaml")
	if raw, err := os.ReadFile(policiesPath); err == nil {
		var pc PoliciesConfig
		if err := DecodeStrictYAML(raw, &pc); err != nil {
			return nil, fmt.Errorf("config/policies.yaml: %w", err)
		}
		if err := validatePoliciesConfig(&pc); err != nil {
			return nil, fmt.Errorf("config/policies.yaml: %w", err)
		}
		policies = &pc
		hasExplicitPolicies = true
	} else if errors.Is(err, os.ErrNotExist) {
		if env == "production" {
			return nil, errors.New("WF-SECURITY-002: config/policies.yaml is required in production")
		}
		policies = defaultLocalPolicies()
	} else {
		return nil, fmt.Errorf("read config/policies.yaml: %w", err)
	}

	policyDigest, _, err := canon.DigestJSON(policies)
	if err != nil {
		return nil, fmt.Errorf("hash policies: %w", err)
	}

	disabledModels := make(map[string]bool)
	reqApproval := make(map[string]bool)
	if envCfg != nil {
		for _, p := range envCfg.DisabledModelProfiles {
			disabledModels[p] = true
		}
		for _, e := range envCfg.RequireApprovalFor {
			reqApproval[e] = true
		}
	}

	outagePolicy := app.OutagePolicy
	if outagePolicy == "" {
		outagePolicy = "fail"
	}
	if outagePolicy == "suspend" && durability == "L1" {
		if opts.Durability == "L1" && origDurability != "L1" {
			// Explicit runtime L1 override on an L2/L3 app degrades outage_policy to fail.
			outagePolicy = "fail"
		} else {
			return nil, errors.New("WF-CONFIG-008: outage_policy \"suspend\" requires durability L2 or L3")
		}
	}
	if models != nil && durability == "L1" {
		for _, name := range SortedKeys(models.Profiles) {
			prof := models.Profiles[name]
			if prof.OutagePolicy == "suspend" {
				if opts.Durability == "L1" && origDurability != "L1" {
					prof.OutagePolicy = "fail"
					models.Profiles[name] = prof
				} else {
					return nil, fmt.Errorf("WF-CONFIG-008: model profile %q outage_policy \"suspend\" requires durability L2 or L3", name)
				}
			}
		}
	}

	resolved := &Resolved{
		Environment:           env,
		Application:           app,
		Limits:                limits,
		Durability:            durability,
		OutagePolicy:          outagePolicy,
		Storage:               storage,
		Models:                models,
		Policies:              policies,
		HasExplicitPolicies:   hasExplicitPolicies,
		DisabledModelProfiles: disabledModels,
		RequireApprovalFor:    reqApproval,
		PolicyDigest:          policyDigest,
	}

	// Compute canonical configuration_digest (WF-MANIFEST-035)
	cfgProj := map[string]any{
		"environment": env,
		"application": app,
		"durability":  durability,
		"limits":      limits,
		"storage":     storage,
		"models":      models,
		"policies":    policies,
	}
	if envCfg != nil {
		cfgProj["environment_overlay"] = envCfg
	}
	cfgDigest, _, err := canon.DigestJSON(cfgProj)
	if err != nil {
		return nil, fmt.Errorf("hash resolved config: %w", err)
	}
	resolved.ConfigurationDigest = cfgDigest
	return resolved, nil
}

// DefaultL1 creates an in-memory Resolved config for deterministic L1 unit tests.
func DefaultL1(appID string) *Resolved {
	if appID == "" {
		appID = "test_app"
	}
	policies := defaultLocalPolicies()
	policyDigest, _, _ := canon.DigestJSON(policies)
	app := ApplicationConfig{
		SchemaVersion:      wayfoundry.SpecVersion,
		ApplicationID:      appID,
		RuntimeSpecVersion: wayfoundry.SpecVersion,
		Durability:         "L1",
	}
	limits := ResolvedLimits{
		WallClockMS: DefaultWallClockMS,
		Transitions: DefaultTransitions,
		ModelCalls:  DefaultModelCalls,
		ToolCalls:   DefaultToolCalls,
		Retries:     DefaultRetries,
		Concurrency: DefaultConcurrency,
		StateBytes:  DefaultStateBytes,
	}
	cfgDigest, _, _ := canon.DigestJSON(map[string]any{
		"environment": "test",
		"application": app,
		"durability":  "L1",
		"limits":      limits,
		"policies":    policies,
	})
	return &Resolved{
		Environment:           "test",
		Application:           app,
		Limits:                limits,
		Durability:            "L1",
		Policies:              policies,
		HasExplicitPolicies:   false,
		DisabledModelProfiles: map[string]bool{},
		RequireApprovalFor:    map[string]bool{},
		ConfigurationDigest:   cfgDigest,
		PolicyDigest:          policyDigest,
	}
}

func defaultLocalPolicies() *PoliciesConfig {
	return &PoliciesConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Authorization: AuthorizationPolicy{
			Default: "deny",
			Grants:  []AuthorizationGrant{},
		},
		Approval: ApprovalPolicy{
			Default: "required",
			Rules:   []ApprovalRule{},
		},
	}
}

func validateApplicationConfig(a *ApplicationConfig, isProduction bool) error {
	if a.SchemaVersion != wayfoundry.SpecVersion {
		return fmt.Errorf("schema_version must be %q, got %q", wayfoundry.SpecVersion, a.SchemaVersion)
	}
	if a.RuntimeSpecVersion != wayfoundry.SpecVersion {
		return fmt.Errorf("runtime_spec_version must be %q, got %q", wayfoundry.SpecVersion, a.RuntimeSpecVersion)
	}
	if !appIDRe.MatchString(a.ApplicationID) || len(a.ApplicationID) > 63 {
		return fmt.Errorf("invalid application_id %q", a.ApplicationID)
	}
	if a.Durability != "" && a.Durability != "L1" && a.Durability != "L2" && a.Durability != "L3" {
		return fmt.Errorf("durability must be L1, L2, or L3, got %q", a.Durability)
	}
	if a.OutagePolicy != "" && a.OutagePolicy != "fail" && a.OutagePolicy != "suspend" {
		return fmt.Errorf("outage_policy must be \"fail\" or \"suspend\", got %q", a.OutagePolicy)
	}
	if a.Durability == "L1" && a.Storage != nil {
		return errors.New("storage must be absent when durability is L1")
	}
	if a.Storage != nil {
		if err := validateStorageConfig(a.Storage); err != nil {
			return err
		}
		if a.Durability != "" {
			if err := validateStorageForDurability(a.Durability, a.Storage); err != nil {
				return err
			}
		}
	}
	if a.Limits != nil {
		if _, err := resolveLimits(a.Limits); err != nil {
			return err
		}
	}
	for k, ad := range a.Adapters {
		if err := validateAdapterConfig("adapters."+k, ad, isProduction); err != nil {
			return err
		}
	}
	for k, ad := range a.ModelProviders {
		if !profileNameRe.MatchString(k) {
			return fmt.Errorf("invalid model_providers key %q", k)
		}
		if err := validateAdapterConfig("model_providers."+k, ad, isProduction); err != nil {
			return err
		}
	}
	return nil
}

func validateEnvironmentConfig(e *EnvironmentConfig, isProduction bool) error {
	if e.SchemaVersion != wayfoundry.SpecVersion {
		return fmt.Errorf("schema_version must be %q", wayfoundry.SpecVersion)
	}
	if e.Durability != "" && e.Durability != "L1" && e.Durability != "L2" && e.Durability != "L3" {
		return fmt.Errorf("invalid durability %q", e.Durability)
	}
	if e.OutagePolicy != "" && e.OutagePolicy != "fail" && e.OutagePolicy != "suspend" {
		return fmt.Errorf("invalid outage_policy %q (must be \"fail\" or \"suspend\")", e.OutagePolicy)
	}
	if e.Durability == "L1" && e.Storage != nil {
		return errors.New("storage must be absent when durability is L1")
	}
	if e.Storage != nil {
		if err := validateStorageConfig(e.Storage); err != nil {
			return err
		}
		if e.Durability != "" {
			if err := validateStorageForDurability(e.Durability, e.Storage); err != nil {
				return err
			}
		}
	}
	if e.Limits != nil {
		if _, err := resolveLimits(e.Limits); err != nil {
			return err
		}
	}
	for k, ad := range e.Adapters {
		if err := validateAdapterConfig("adapters."+k, ad, isProduction); err != nil {
			return err
		}
	}
	for k, ad := range e.ModelProviders {
		if err := validateAdapterConfig("model_providers."+k, ad, isProduction); err != nil {
			return err
		}
	}
	return nil
}

func validateStorageConfig(s *StorageConfig) error {
	switch s.Metadata.Kind {
	case "sqlite":
		if err := ValidateRelativePath(s.Metadata.Path); err != nil {
			return fmt.Errorf("storage.metadata.path: %w", err)
		}
		if s.Metadata.DSNSecret != "" {
			return errors.New("storage.metadata.dsn_secret is only valid for postgres metadata")
		}
	case "postgres":
		if s.Metadata.Path != "" {
			return errors.New("storage.metadata.path is only valid for sqlite metadata")
		}
		if !secretRefRe.MatchString(s.Metadata.DSNSecret) {
			return errors.New("WF-CONFIG-004: storage.metadata.dsn_secret must be an opaque secret:// reference")
		}
		if s.Metadata.Schema != "" && !pgSchemaRe.MatchString(s.Metadata.Schema) {
			return fmt.Errorf("storage.metadata.schema: invalid identifier %q", s.Metadata.Schema)
		}
		if s.Metadata.MaxOpenConns < 0 || s.Metadata.MaxOpenConns > 256 {
			return fmt.Errorf("storage.metadata.max_open_conns must be between 0 and 256, got %d", s.Metadata.MaxOpenConns)
		}
		var leaseMS, hbMS int64
		if s.Metadata.LeaseTTL != "" {
			ms, err := ParseDuration(s.Metadata.LeaseTTL)
			if err != nil {
				return fmt.Errorf("storage.metadata.lease_ttl: %w", err)
			}
			leaseMS = ms
		}
		if s.Metadata.HeartbeatInterval != "" {
			ms, err := ParseDuration(s.Metadata.HeartbeatInterval)
			if err != nil {
				return fmt.Errorf("storage.metadata.heartbeat_interval: %w", err)
			}
			hbMS = ms
		}
		if leaseMS > 0 && hbMS > 0 && hbMS >= leaseMS {
			return errors.New("storage.metadata.heartbeat_interval must be strictly less than lease_ttl")
		}
		if s.Metadata.PollInterval != "" {
			if _, err := ParseDuration(s.Metadata.PollInterval); err != nil {
				return fmt.Errorf("storage.metadata.poll_interval: %w", err)
			}
		}
	default:
		return fmt.Errorf("storage.metadata.kind must be sqlite or postgres, got %q", s.Metadata.Kind)
	}

	switch s.Artifacts.Kind {
	case "filesystem":
		if err := ValidateRelativePath(s.Artifacts.Root); err != nil {
			return fmt.Errorf("storage.artifacts.root: %w", err)
		}
	case "postgres":
		if s.Metadata.Kind != "postgres" {
			return errors.New("storage.artifacts.kind=postgres requires storage.metadata.kind=postgres")
		}
		if s.Artifacts.Root != "" {
			return errors.New("storage.artifacts.root is only valid for filesystem artifacts")
		}
	default:
		return fmt.Errorf("storage.artifacts.kind must be filesystem or postgres, got %q", s.Artifacts.Kind)
	}
	return nil
}

func validateStorageForDurability(durability string, s *StorageConfig) error {
	if s == nil {
		return nil
	}
	switch durability {
	case "L2":
		if s.Metadata.Kind != "sqlite" {
			return fmt.Errorf("WF-CONFIG-008: durability L2 requires storage.metadata.kind=sqlite, got %q", s.Metadata.Kind)
		}
	case "L3":
		if s.Metadata.Kind != "postgres" {
			return fmt.Errorf("WF-CONFIG-008: durability L3 requires storage.metadata.kind=postgres, got %q", s.Metadata.Kind)
		}
	}
	return nil
}

func validateAdapterConfig(prefix string, ad AdapterConfig, isProduction bool) error {
	if ad.Driver != "" && !profileNameRe.MatchString(ad.Driver) {
		return fmt.Errorf("%s.driver: invalid driver name %q", prefix, ad.Driver)
	}
	if ad.AllowInsecureConnection && isProduction {
		return fmt.Errorf("%s.allow_insecure_connection is forbidden in production", prefix)
	}
	if ad.Endpoint != "" {
		if !httpsEndptRe.MatchString(ad.Endpoint) {
			if !(ad.AllowInsecureConnection && httpEndptRe.MatchString(ad.Endpoint)) {
				return fmt.Errorf("%s.endpoint must be an https:// URI (or set allow_insecure_connection: true for http:// outside production)", prefix)
			}
		}
	}
	if ad.Credential != "" && !secretRefRe.MatchString(ad.Credential) {
		return fmt.Errorf("WF-CONFIG-004: %s.credential must be an opaque secret:// reference", prefix)
	}
	if ad.Timeout != "" {
		if _, err := ParseDuration(ad.Timeout); err != nil {
			return fmt.Errorf("%s.timeout: %w", prefix, err)
		}
	}
	return nil
}

func applyEnvironmentOverlay(app *ApplicationConfig, env *EnvironmentConfig) {
	if env.Durability != "" {
		app.Durability = env.Durability
		if env.Durability == "L1" {
			app.Storage = nil
		}
	}
	if env.OutagePolicy != "" {
		app.OutagePolicy = env.OutagePolicy
	}
	if env.Storage != nil {
		cp := *env.Storage
		app.Storage = &cp
	}
	if env.Limits != nil {
		if app.Limits == nil {
			app.Limits = &LimitsConfig{}
		}
		if env.Limits.WallClock != "" {
			app.Limits.WallClock = env.Limits.WallClock
		}
		if env.Limits.Transitions != nil {
			v := *env.Limits.Transitions
			app.Limits.Transitions = &v
		}
		if env.Limits.ModelCalls != nil {
			v := *env.Limits.ModelCalls
			app.Limits.ModelCalls = &v
		}
		if env.Limits.ToolCalls != nil {
			v := *env.Limits.ToolCalls
			app.Limits.ToolCalls = &v
		}
		if env.Limits.Concurrency != nil {
			v := *env.Limits.Concurrency
			app.Limits.Concurrency = &v
		}
		if env.Limits.Retries != nil {
			v := *env.Limits.Retries
			app.Limits.Retries = &v
		}
		if env.Limits.StateBytes != nil {
			v := *env.Limits.StateBytes
			app.Limits.StateBytes = &v
		}
	}
	if len(env.Adapters) > 0 {
		if app.Adapters == nil {
			app.Adapters = make(map[string]AdapterConfig)
		}
		for k, v := range env.Adapters {
			app.Adapters[k] = v
		}
	}
	if len(env.ModelProviders) > 0 {
		if app.ModelProviders == nil {
			app.ModelProviders = make(map[string]AdapterConfig)
		}
		for k, v := range env.ModelProviders {
			app.ModelProviders[k] = v
		}
	}
}

func resolveLimits(lc *LimitsConfig) (ResolvedLimits, error) {
	out := ResolvedLimits{
		WallClockMS: DefaultWallClockMS,
		Transitions: DefaultTransitions,
		ModelCalls:  DefaultModelCalls,
		ToolCalls:   DefaultToolCalls,
		Retries:     DefaultRetries,
		Concurrency: DefaultConcurrency,
		StateBytes:  DefaultStateBytes,
	}
	if lc == nil {
		return out, nil
	}
	if lc.WallClock != "" {
		ms, err := ParseDuration(lc.WallClock)
		if err != nil {
			return out, err
		}
		if ms < 1 || ms > MaxWallClockMS {
			return out, fmt.Errorf("wall_clock %dms outside 1..%d", ms, MaxWallClockMS)
		}
		out.WallClockMS = ms
	}
	if lc.Transitions != nil {
		if *lc.Transitions < 1 || *lc.Transitions > MaxTransitions {
			return out, fmt.Errorf("transitions %d outside 1..%d", *lc.Transitions, MaxTransitions)
		}
		out.Transitions = *lc.Transitions
	}
	if lc.ModelCalls != nil {
		if *lc.ModelCalls < 0 || *lc.ModelCalls > MaxModelCalls {
			return out, fmt.Errorf("model_calls %d outside 0..%d", *lc.ModelCalls, MaxModelCalls)
		}
		out.ModelCalls = *lc.ModelCalls
	}
	if lc.ToolCalls != nil {
		if *lc.ToolCalls < 0 || *lc.ToolCalls > MaxToolCalls {
			return out, fmt.Errorf("tool_calls %d outside 0..%d", *lc.ToolCalls, MaxToolCalls)
		}
		out.ToolCalls = *lc.ToolCalls
	}
	if lc.Retries != nil {
		if *lc.Retries < 0 || *lc.Retries > MaxRetries {
			return out, fmt.Errorf("retries %d outside 0..%d", *lc.Retries, MaxRetries)
		}
		out.Retries = *lc.Retries
	}
	if lc.Concurrency != nil {
		if *lc.Concurrency < 1 || *lc.Concurrency > MaxConcurrency {
			return out, fmt.Errorf("concurrency %d outside 1..%d", *lc.Concurrency, MaxConcurrency)
		}
		out.Concurrency = *lc.Concurrency
	}
	if lc.StateBytes != nil {
		if *lc.StateBytes < MinStateBytes || *lc.StateBytes > MaxStateBytes {
			return out, fmt.Errorf("state_bytes %d outside %d..%d", *lc.StateBytes, MinStateBytes, MaxStateBytes)
		}
		out.StateBytes = *lc.StateBytes
	}
	return out, nil
}

func validateModelsConfig(m *ModelsConfig) error {
	if m.SchemaVersion != wayfoundry.SpecVersion {
		return fmt.Errorf("schema_version must be %q", wayfoundry.SpecVersion)
	}
	if len(m.Profiles) == 0 {
		return errors.New("profiles must contain at least one profile")
	}
	for name, p := range m.Profiles {
		if !profileNameRe.MatchString(name) {
			return fmt.Errorf("invalid model profile name %q", name)
		}
		if !profileNameRe.MatchString(p.Provider) {
			return fmt.Errorf("profile %q: invalid provider %q", name, p.Provider)
		}
		if !providerModRe.MatchString(p.Model) {
			return fmt.Errorf("profile %q: invalid model %q", name, p.Model)
		}
		if _, err := ParseDuration(p.Timeout); err != nil {
			return fmt.Errorf("profile %q timeout: %w", name, err)
		}
		if p.RetryCeiling < 0 || p.RetryCeiling > 2 {
			return fmt.Errorf("profile %q: retry_ceiling must be 0..2", name)
		}
		if p.TokenCeiling < 1 || p.TokenCeiling > 1048576 {
			return fmt.Errorf("profile %q: token_ceiling out of range", name)
		}
		if p.CostCeilingMicrounits < 0 || p.CostCeilingMicrounits > wayfoundry.MaxIJSONInt {
			return fmt.Errorf("profile %q: cost_ceiling_microunits out of range", name)
		}
		if p.ResponseContract != "required" {
			return fmt.Errorf("profile %q: response_contract must be 'required'", name)
		}
		if p.OutagePolicy != "" && p.OutagePolicy != "fail" && p.OutagePolicy != "suspend" {
			return fmt.Errorf("profile %q: outage_policy must be \"fail\" or \"suspend\", got %q", name, p.OutagePolicy)
		}
	}
	return nil
}

// EffectiveModelOutagePolicy returns the effective outage policy ("fail" or "suspend")
// for a model profile, preferring the per-profile override over the app/environment default
// and forcing "fail" under L1 durability.
func (r *Resolved) EffectiveModelOutagePolicy(prof ModelProfile) string {
	if r == nil || r.Durability == "L1" {
		return "fail"
	}
	if prof.OutagePolicy != "" {
		return prof.OutagePolicy
	}
	if r.OutagePolicy != "" {
		return r.OutagePolicy
	}
	return "fail"
}

func validatePoliciesConfig(p *PoliciesConfig) error {
	if p.SchemaVersion != wayfoundry.SpecVersion {
		return fmt.Errorf("schema_version must be %q", wayfoundry.SpecVersion)
	}
	if p.Authorization.Default != "deny" {
		return errors.New("authorization.default must be 'deny'")
	}
	if p.Approval.Default != "required" {
		return errors.New("approval.default must be 'required'")
	}
	seenRules := make(map[string]bool)
	for _, g := range p.Authorization.Grants {
		if !ruleIDRe.MatchString(g.RuleID) {
			return fmt.Errorf("invalid grant rule_id %q", g.RuleID)
		}
		if seenRules[g.RuleID] {
			return fmt.Errorf("WF-SECURITY-002: duplicate rule_id %q", g.RuleID)
		}
		seenRules[g.RuleID] = true
		hasDestroy := containsStr(g.Effects, "destroy")
		for _, sc := range g.Scopes {
			if !policyScopeRe.MatchString(sc) {
				return fmt.Errorf("grant %q: invalid scope %q", g.RuleID, sc)
			}
			if hasDestroy && strings.Contains(sc, "*") {
				return fmt.Errorf("WF-TOOL-010: grant %q must not use wildcard scope %q with destroy effect", g.RuleID, sc)
			}
		}
	}
	for _, r := range p.Approval.Rules {
		if !ruleIDRe.MatchString(r.RuleID) {
			return fmt.Errorf("invalid approval rule_id %q", r.RuleID)
		}
		if seenRules[r.RuleID] {
			return fmt.Errorf("WF-SECURITY-002: duplicate rule_id %q", r.RuleID)
		}
		seenRules[r.RuleID] = true
		if _, err := ParseDuration(r.Validity); err != nil {
			return fmt.Errorf("approval rule %q validity: %w", r.RuleID, err)
		}
		if r.Decision != "authenticated_human" && r.Decision != "trusted_waiver" {
			return fmt.Errorf("approval rule %q: invalid decision %q", r.RuleID, r.Decision)
		}
		if r.Decision == "authenticated_human" && len(r.DeciderPrincipalClasses) == 0 {
			return fmt.Errorf("approval rule %q: decider_principal_classes required for authenticated_human", r.RuleID)
		}
		if r.Decision == "trusted_waiver" && (len(r.DeciderPrincipalClasses) > 0 || r.SelfApproval) {
			return fmt.Errorf("approval rule %q: trusted_waiver forbids decider_principal_classes and self_approval", r.RuleID)
		}
		if containsStr(r.Effects, "destroy") && strings.Contains(r.Scope, "*") {
			return fmt.Errorf("WF-TOOL-010: approval rule %q must not use wildcard scope %q with destroy", r.RuleID, r.Scope)
		}
	}
	return nil
}

// Principal models an authenticated actor (common.schema.json#/$defs/principal).
type Principal struct {
	PrincipalID          string `json:"principal_id"`
	PrincipalClass       string `json:"principal_class"`
	AuthenticationMethod string `json:"authentication_method"`
	Assurance            string `json:"assurance"`
}

// AuthzResult is the result of evaluating a tool authorization check.
type AuthzResult struct {
	Allowed       bool
	MatchedRuleID string
	PolicyDigest  string
	Reason        string
}

// Authorize evaluates WF-SECURITY-001 and WF-SECURITY-002 for action "invoke" or "approve".
func (r *Resolved) Authorize(principal Principal, graphID, toolID string, effects, scopes []string, action string) AuthzResult {
	if r.Policies == nil {
		return AuthzResult{Allowed: false, PolicyDigest: r.PolicyDigest, Reason: "policy unavailable"}
	}
	// Check explicit grants first.
	for _, g := range r.Policies.Authorization.Grants {
		if g.PrincipalClass != principal.PrincipalClass {
			continue
		}
		if !containsStr(g.Environments, r.Environment) {
			continue
		}
		if !containsStr(g.Actions, action) {
			continue
		}
		if !containsStr(g.Graphs, graphID) {
			continue
		}
		if !containsStr(g.Tools, toolID) {
			continue
		}
		if !effectsSubset(effects, g.Effects) {
			continue
		}
		if !allScopesMatch(scopes, g.Scopes) {
			continue
		}
		return AuthzResult{
			Allowed:       true,
			MatchedRuleID: g.RuleID,
			PolicyDigest:  r.PolicyDigest,
			Reason:        fmt.Sprintf("matched authorization grant %s", g.RuleID),
		}
	}

	// Safe local default in development/test when config/policies.yaml is omitted (WF-SECURITY-002):
	// pure and read tools are permitted for local operators on action "invoke";
	// mutating tools (write/communicate/destroy) are also permitted to enter approval flow in local dev/test
	// and approvers are allowed to approve in local dev/test when no explicit policies.yaml is present.
	if !r.HasExplicitPolicies && (r.Environment == "development" || r.Environment == "test") {
		if action == "invoke" {
			return AuthzResult{
				Allowed:       true,
				MatchedRuleID: "local_dev_default_invoke",
				PolicyDigest:  r.PolicyDigest,
				Reason:        "allowed by safe local development/test default policy",
			}
		}
		if action == "approve" {
			return AuthzResult{
				Allowed:       true,
				MatchedRuleID: "local_dev_default_approve",
				PolicyDigest:  r.PolicyDigest,
				Reason:        "allowed by safe local development/test approval default",
			}
		}
	}

	return AuthzResult{
		Allowed:      false,
		PolicyDigest: r.PolicyDigest,
		Reason:       fmt.Sprintf("default deny: no authorization grant matched principal %s for %s on %s", principal.PrincipalClass, action, toolID),
	}
}

// ApprovalRequirement describes whether a tool call requires approval, who may decide, and expiry.
type ApprovalRequirement struct {
	Required                bool
	Waived                  bool
	MatchedRuleID           string
	DeciderPrincipalClasses []string
	SelfApprovalAllowed     bool
	Validity                time.Duration
}

// EvaluateApproval evaluates WF-TOOL-009, WF-APPROVAL-002, and WF-SECURITY-002.
func (r *Resolved) EvaluateApproval(requester Principal, graphID, toolID string, effects, scopes []string) ApprovalRequirement {
	// Does any effect require approval by default or via environment overlay?
	needsApproval := false
	for _, e := range effects {
		if e == "write" || e == "communicate" || e == "destroy" || r.RequireApprovalFor[e] {
			needsApproval = true
			break
		}
	}
	if !needsApproval {
		return ApprovalRequirement{Required: false}
	}

	if r.Policies != nil {
		for _, rule := range r.Policies.Approval.Rules {
			if rule.RequesterPrincipalClass != requester.PrincipalClass {
				continue
			}
			if rule.Environment != r.Environment || rule.Graph != graphID || rule.Tool != toolID {
				continue
			}
			if !effectsSubset(effects, rule.Effects) {
				continue
			}
			allMatch := true
			for _, sc := range scopes {
				if !canon.ScopeMatchesPattern(rule.Scope, sc) {
					allMatch = false
					break
				}
			}
			if !allMatch {
				continue
			}
			ms, err := ParseDuration(rule.Validity)
			if err != nil {
				ms = int64((24 * time.Hour) / time.Millisecond)
			}
			if rule.Decision == "trusted_waiver" {
				return ApprovalRequirement{
					Required:      false,
					Waived:        true,
					MatchedRuleID: rule.RuleID,
					Validity:      time.Duration(ms) * time.Millisecond,
				}
			}
			return ApprovalRequirement{
				Required:                true,
				MatchedRuleID:           rule.RuleID,
				DeciderPrincipalClasses: append([]string(nil), rule.DeciderPrincipalClasses...),
				SelfApprovalAllowed:     rule.SelfApproval,
				Validity:                time.Duration(ms) * time.Millisecond,
			}
		}
	}

	// Conservative default: approval is required, self-approval denied (WF-APPROVAL-002, WF-APPROVAL-006).
	return ApprovalRequirement{
		Required:            true,
		MatchedRuleID:       "default_approval_required",
		SelfApprovalAllowed: false,
		Validity:            24 * time.Hour,
	}
}

func containsStr(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

func effectsSubset(need, granted []string) bool {
	for _, e := range need {
		if !containsStr(granted, e) {
			return false
		}
	}
	return true
}

func allScopesMatch(concrete, patterns []string) bool {
	for _, c := range concrete {
		matched := false
		for _, p := range patterns {
			if canon.ScopeMatchesPattern(p, c) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

// ParameterDigest computes SHA-256 over the canonical resolved model parameters object (WF-MODEL-002).
func ParameterDigest(params *ModelParameters) (string, error) {
	if params == nil {
		d, _, err := canon.DigestJSON(map[string]any{})
		return d, err
	}
	d, _, err := canon.DigestJSON(params)
	return d, err
}

// GraphConfigurationDigest computes a scoped configuration & policy digest for one graph's
// transitive dependency closure (reachable graphs, tools, model profiles, and tool effects).
// Editing unrelated model profiles or policies for other graphs does not change this digest.
func (r *Resolved) GraphConfigurationDigest(reachableGraphs, reachableTools, reachableModels, reachableEffects []string) (string, error) {
	graphSet := make(map[string]bool, len(reachableGraphs))
	for _, g := range reachableGraphs {
		graphSet[g] = true
	}
	toolSet := make(map[string]bool, len(reachableTools))
	for _, t := range reachableTools {
		toolSet[t] = true
	}
	effectSet := make(map[string]bool, len(reachableEffects))
	for _, e := range reachableEffects {
		effectSet[e] = true
	}

	scopedModels := make(map[string]ModelProfile)
	scopedDisabled := make([]string, 0)
	scopedProviders := make(map[string]AdapterConfig)
	if r.Models != nil {
		for _, mp := range reachableModels {
			if prof, ok := r.Models.Profiles[mp]; ok {
				scopedModels[mp] = prof
				if r.DisabledModelProfiles[mp] {
					scopedDisabled = append(scopedDisabled, mp)
				}
				if provCfg, ok := r.Application.ModelProviders[prof.Provider]; ok {
					scopedProviders[prof.Provider] = provCfg
				}
			}
		}
	}
	sort.Strings(scopedDisabled)

	scopedReqApproval := make([]string, 0)
	for eff := range r.RequireApprovalFor {
		if effectSet[eff] {
			scopedReqApproval = append(scopedReqApproval, eff)
		}
	}
	sort.Strings(scopedReqApproval)

	scopedGrants := make([]AuthorizationGrant, 0)
	scopedApprovalRules := make([]ApprovalRule, 0)
	authzDefault := "deny"
	approvalDefault := "required"
	if r.Policies != nil {
		authzDefault = r.Policies.Authorization.Default
		approvalDefault = r.Policies.Approval.Default
		for _, g := range r.Policies.Authorization.Grants {
			if !containsStr(g.Environments, r.Environment) {
				continue
			}
			graphMatch := false
			for _, gg := range g.Graphs {
				if graphSet[gg] {
					graphMatch = true
					break
				}
			}
			toolMatch := false
			for _, gt := range g.Tools {
				if toolSet[gt] {
					toolMatch = true
					break
				}
			}
			if graphMatch && toolMatch {
				scopedGrants = append(scopedGrants, g)
			}
		}
		for _, rule := range r.Policies.Approval.Rules {
			if rule.Environment != r.Environment {
				continue
			}
			if graphSet[rule.Graph] && toolSet[rule.Tool] {
				scopedApprovalRules = append(scopedApprovalRules, rule)
			}
		}
	}

	effectiveOutagePolicy := r.OutagePolicy
	if effectiveOutagePolicy == "" {
		effectiveOutagePolicy = "fail"
	}

	proj := map[string]any{
		"environment":             r.Environment,
		"durability":              r.Durability,
		"outage_policy":           effectiveOutagePolicy,
		"limits":                  r.Limits,
		"storage":                 r.Storage,
		"models":                  scopedModels,
		"disabled_model_profiles": scopedDisabled,
		"model_providers":         scopedProviders,
		"has_explicit_policies":   r.HasExplicitPolicies,
		"authorization_default":   authzDefault,
		"authorization_grants":    scopedGrants,
		"approval_default":        approvalDefault,
		"approval_rules":          scopedApprovalRules,
		"require_approval_for":    scopedReqApproval,
	}
	d, _, err := canon.DigestJSON(proj)
	return d, err
}

// SortedKeys returns map keys in ascending Unicode code-point order.
func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
