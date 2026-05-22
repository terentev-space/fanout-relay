package config

type Config struct {
	Server ServerConfig  `yaml:"server"`
	UI     UIConfig      `yaml:"ui"`
	Routes []RouteConfig `yaml:"routes"`
}

type ServerConfig struct {
	Listen                   string   `yaml:"listen"`
	ReadHeaderTimeoutSeconds int      `yaml:"read_header_timeout_seconds"`
	RequestTimeoutSeconds    int      `yaml:"request_timeout_seconds"`
	MaxBodySizeMB            int64    `yaml:"max_body_size_mb"`
	TrustedProxies           []string `yaml:"trusted_proxies"`
}

type UIConfig struct {
	Enabled   bool   `yaml:"enabled"`
	Path      string `yaml:"path"`
	AccessKey string `yaml:"access_key"`
}

type RouteConfig struct {
	Name        string           `yaml:"name"`
	Enabled     bool             `yaml:"enabled"`
	Path        string           `yaml:"path"`
	Methods     []string         `yaml:"methods"`
	Defaults    DefaultsConfig   `yaml:"defaults"`
	Response    ResponseConfig   `yaml:"response"`
	Validations ValidationConfig `yaml:"validations"`
	Modify      ModifyConfig     `yaml:"modify"`
	Targets     []TargetConfig   `yaml:"targets"`
}

type DefaultsConfig struct {
	Args map[string]string `yaml:"args"`
}

type ResponseConfig struct {
	Mode          string `yaml:"mode"`
	SuccessStatus int    `yaml:"success_status"`
	FailStatus    int    `yaml:"fail_status"`
}

type ValidationConfig struct {
	Args    map[string]ValidationRule `yaml:"args"`
	IPs     IPValidationConfig        `yaml:"ips"`
	Headers []NamedValidationRule     `yaml:"headers"`
	Queries []NamedValidationRule     `yaml:"queries"`
}

type IPValidationConfig struct {
	Mode   string   `yaml:"mode"`
	Values []string `yaml:"values"`
}

type NamedValidationRule struct {
	Name           string `yaml:"name"`
	ValidationRule `yaml:",inline"`
}

type ValidationRule struct {
	Type      string   `yaml:"type"`
	Required  bool     `yaml:"required"`
	Default   string   `yaml:"default"`
	Allowed   []string `yaml:"allowed"`
	Regex     string   `yaml:"regex"`
	Equals    string   `yaml:"equals"`
	Contains  string   `yaml:"contains"`
	Min       *float64 `yaml:"min"`
	Max       *float64 `yaml:"max"`
	MinLength *int     `yaml:"min_length"`
	MaxLength *int     `yaml:"max_length"`
}

type ModifyConfig struct {
	Args    []ModifyRule `yaml:"args"`
	Headers []ModifyRule `yaml:"headers"`
	Queries []ModifyRule `yaml:"queries"`
}

type ModifyRule struct {
	Name   string `yaml:"name"`
	Action string `yaml:"action"`
	Value  string `yaml:"value"`
	Old    string `yaml:"old"`
	New    string `yaml:"new"`
}

type TargetConfig struct {
	Name           string     `yaml:"name"`
	URL            string     `yaml:"url"`
	TimeoutSeconds int        `yaml:"timeout_seconds"`
	Logs           TargetLogs `yaml:"logs"`
}

type TargetLogs struct {
	Success LogEndpointConfig `yaml:"success"`
	Fail    LogEndpointConfig `yaml:"fail"`
}

type LogEndpointConfig struct {
	URL  string `yaml:"url"`
	Mode string `yaml:"mode"`
}

const (
	ResponseFirstSuccess = "first_success"
	ResponseAllSuccess   = "all_success"
	ResponseAlways200    = "always_200"
	ResponseAggregate    = "aggregate"

	LogOff        = "off"
	LogMessage    = "message"
	LogMessageURL = "message_url"
	LogFull       = "full"
)
