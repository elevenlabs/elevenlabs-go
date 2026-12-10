package wif

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	configEnv         = "ELEVENLABS_WIF_CONFIG"
	configType        = "elevenlabs_workload_identity_federation"
	poolURNPrefix     = "urn:elevenlabs-xi:workload_identity_federation:"
	resourceURNPrefix = "urn:elevenlabs-xi:api_key:"
)

var (
	topLevelFields = fieldSet("type", "version", "pool", "resource", "scope", "token_source")
	sourceFields   = map[string]map[string]bool{
		"file":           fieldSet("type", "path", "format", "json_field"),
		"env":            fieldSet("type", "name"),
		"github_actions": fieldSet("type", "audience"),
		"gcp":            fieldSet("type", "audience"),
		"azure":          fieldSet("type", "audience", "client_id"),
		"aws":            fieldSet("type", "audience"),
	}
)

func fieldSet(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

// Options are workload identity federation settings: which pool and API key to exchange for, and the source token.
type Options struct {
	// Pool is the workload identity pool URN, urn:elevenlabs-xi:workload_identity_federation:<id>.
	Pool string
	// Resource is the API key URN, urn:elevenlabs-xi:api_key:<id>.
	Resource string
	// Scope optionally narrows the access token.
	Scope string
	// TokenSource produces the workload's ID token. A built-in source with no Audience uses the pool.
	TokenSource TokenSource
}

// Credentials are validated workload identity federation settings; pass them to option.WithWorkloadIdentity.
type Credentials struct {
	pool     string
	resource string
	scope    string
	source   TokenSource
	origin   string
}

// NewCredentials validates the options.
func NewCredentials(options Options) (*Credentials, error) {
	return newCredentials(options, "argument")
}

func newCredentials(options Options, origin string) (*Credentials, error) {
	if !strings.HasPrefix(options.Pool, poolURNPrefix) || options.Pool == poolURNPrefix {
		return nil, configInvalid("pool must start with " + poolURNPrefix)
	}
	if !strings.HasPrefix(options.Resource, resourceURNPrefix) || options.Resource == resourceURNPrefix {
		return nil, configInvalid("resource must start with " + resourceURNPrefix)
	}
	if options.TokenSource == nil {
		return nil, configInvalid("token_source is required")
	}
	return &Credentials{
		pool:     options.Pool,
		resource: options.Resource,
		scope:    options.Scope,
		source:   withDefaultAudience(options.TokenSource, options.Pool),
		origin:   origin,
	}, nil
}

// withDefaultAudience copies a built-in source that has no audience, so the caller's value is left alone.
func withDefaultAudience(source TokenSource, pool string) TokenSource {
	switch s := source.(type) {
	case *GitHubActionsSource:
		if s.Audience == "" {
			return &GitHubActionsSource{Audience: pool}
		}
	case *GCPSource:
		if s.Audience == "" {
			return &GCPSource{Audience: pool}
		}
	case *AzureSource:
		if s.Audience == "" {
			return &AzureSource{Audience: pool, ClientID: s.ClientID}
		}
	case *AWSSource:
		if s.Audience == "" {
			return &AWSSource{Audience: pool}
		}
	}
	return source
}

// Pool is the workload identity pool URN.
func (c *Credentials) Pool() string { return c.pool }

// Resource is the API key URN.
func (c *Credentials) Resource() string { return c.resource }

func (c *Credentials) String() string {
	return "WorkloadIdentityCredentials{pool=" + c.pool + " resource=" + c.resource + "}"
}

// CredentialsFromFile reads a WIF config file; a relative file source path is relative to the config's directory.
func CredentialsFromFile(path string) (*Credentials, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, configInvalid("cannot read " + path + ": " + osReason(err))
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}
	return credentialsFromConfig(data, filepath.Dir(absolute), "WIF config "+path, path+" is not valid JSON")
}

// CredentialsFromConfig parses a WIF config document. Platforms loading tenant configs should check pool and
// resource first.
func CredentialsFromConfig(config []byte, baseDir string) (*Credentials, error) {
	return credentialsFromConfig(config, baseDir, "WIF config object", "the config is not valid JSON")
}

// CredentialsFromEnv reads the file ELEVENLABS_WIF_CONFIG names; nil, nil when it is unset.
func CredentialsFromEnv() (*Credentials, error) {
	path := os.Getenv(configEnv)
	if path == "" {
		return nil, nil
	}
	return CredentialsFromFile(path)
}

func credentialsFromConfig(data []byte, baseDir, origin, notJSON string) (*Credentials, error) {
	var parsed any
	if json.Unmarshal(data, &parsed) != nil {
		return nil, configInvalid(notJSON)
	}
	config, ok := parsed.(map[string]any)
	if !ok {
		return nil, configInvalid("the config must be a JSON object")
	}
	if err := rejectUnknown(config, topLevelFields, "config"); err != nil {
		return nil, err
	}
	if config["type"] != configType {
		return nil, configInvalid("type must be " + configType)
	}
	if version, ok := config["version"].(float64); !ok || version != 1 {
		return nil, configInvalid("version must be 1")
	}
	pool, err := stringField(config, "pool", "", true)
	if err != nil {
		return nil, err
	}
	resource, err := stringField(config, "resource", "", true)
	if err != nil {
		return nil, err
	}
	scope, err := stringField(config, "scope", "", false)
	if err != nil {
		return nil, err
	}
	sourceConfig, ok := config["token_source"].(map[string]any)
	if !ok {
		return nil, configInvalid("token_source is required")
	}
	source, err := sourceFromConfig(sourceConfig, pool, baseDir)
	if err != nil {
		return nil, err
	}
	return newCredentials(Options{Pool: pool, Resource: resource, Scope: scope, TokenSource: source}, origin)
}

func sourceFromConfig(source map[string]any, pool, baseDir string) (TokenSource, error) {
	kind, _ := source["type"].(string)
	allowed, ok := sourceFields[kind]
	if !ok {
		kinds := make([]string, 0, len(sourceFields))
		for name := range sourceFields {
			kinds = append(kinds, name)
		}
		sort.Strings(kinds)
		return nil, configInvalid("token_source.type must be one of " + strings.Join(kinds, ", "))
	}
	if err := rejectUnknown(source, allowed, "token_source"); err != nil {
		return nil, err
	}
	const prefix = "token_source."
	audience, err := stringField(source, "audience", prefix, false)
	if err != nil {
		return nil, err
	}
	if audience == "" {
		audience = pool
	}
	switch kind {
	case "file":
		path, err := stringField(source, "path", prefix, true)
		if err != nil {
			return nil, err
		}
		if !filepath.IsAbs(path) && baseDir != "" {
			path = filepath.Join(baseDir, path)
		}
		format, err := stringField(source, "format", prefix, false)
		if err != nil {
			return nil, err
		}
		if format == "" {
			format = "text"
		}
		if format != "text" && format != "json" {
			return nil, configInvalid("token_source.format must be text or json")
		}
		jsonField, err := stringField(source, "json_field", prefix, format == "json")
		if err != nil {
			return nil, err
		}
		return &FileSource{Path: path, Format: format, JSONField: jsonField}, nil
	case "env":
		name, err := stringField(source, "name", prefix, true)
		if err != nil {
			return nil, err
		}
		return &EnvSource{Name: name}, nil
	case "github_actions":
		return &GitHubActionsSource{Audience: audience}, nil
	case "gcp":
		return &GCPSource{Audience: audience}, nil
	case "azure":
		clientID, err := stringField(source, "client_id", prefix, false)
		if err != nil {
			return nil, err
		}
		return &AzureSource{Audience: audience, ClientID: clientID}, nil
	}
	return &AWSSource{Audience: audience}, nil
}

func rejectUnknown(object map[string]any, allowed map[string]bool, where string) error {
	var unknown []string
	for key := range object {
		if !allowed[key] {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	sort.Strings(unknown)
	return configInvalid("unknown field " + where + "." + unknown[0])
}

func stringField(object map[string]any, key, prefix string, required bool) (string, error) {
	value, present := object[key]
	if !present || value == nil {
		if required {
			return "", configInvalid(prefix + key + " is required")
		}
		return "", nil
	}
	s, ok := value.(string)
	if !ok || s == "" {
		return "", configInvalid(prefix + key + " must be a non-empty string")
	}
	return s, nil
}
