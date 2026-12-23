// Package commoncfg defines the necessary types to configure the application.
// This minimal configuration is tailored for logging.
package commoncfg

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"time"
)

// LoggerFormat is used to specify the logging format.
type LoggerFormat string

// LoggerTimeType is used to specify the type of time formatting.
type LoggerTimeType string

// SourceValueType represents the source type for retrieving configuration values.
type SourceValueType string

// FileFormat represents the format of a file.
type FileFormat string

// SecretType defines the type of secret used for authentication.
type SecretType string

// Protocol represents the communication protocol.
type Protocol string

// All supported OAuth2 client authentication methods.
// Based on OAuth2 RFC6749, JWT RFC7523 and OIDC specs.
type OAuth2ClientAuthMethod string

const (
	JSONLoggerFormat LoggerFormat = "json"
	TextLoggerFormat LoggerFormat = "text"

	UnixTimeLogger    LoggerTimeType = "unix"
	PatternTimeLogger LoggerTimeType = "pattern"

	GRPCProtocol Protocol = "grpc"
	HTTPProtocol Protocol = "http"

	InsecureSecretType SecretType = "insecure"
	MTLSSecretType     SecretType = "mtls"
	ApiTokenSecretType SecretType = "api-token"
	BasicSecretType    SecretType = "basic"
	OAuth2SecretType   SecretType = "oauth2"

	EmbeddedSourceValue SourceValueType = "embedded"
	EnvSourceValue      SourceValueType = "env"
	FileSourceValue     SourceValueType = "file"

	JSONFileFormat   FileFormat = "json"
	YAMLFileFormat   FileFormat = "yaml"
	BinaryFileFormat FileFormat = "binary"

	OAuth2ClientSecretBasic OAuth2ClientAuthMethod = "basic"   // Basic auth header
	OAuth2ClientSecretPost  OAuth2ClientAuthMethod = "post"    // POST body
	OAuth2ClientSecretJWT   OAuth2ClientAuthMethod = "jwt"     // JWT signed w/ HMAC(secret)
	OAuth2PrivateKeyJWT     OAuth2ClientAuthMethod = "private" // JWT signed w/ private key
	OAuth2None              OAuth2ClientAuthMethod = "none"    // PKCE public clients
)

var ErrFeatureNotFound = errors.New("feature not found")

type BaseConfig struct {
	Application  Application  `yaml:"application" json:"application" mapstructure:"application"`
	FeatureGates FeatureGates `yaml:"featureGates" json:"featureGates" mapstructure:"featureGates"`
	FeatureFlags FeatureFlags `yaml:"featureFlags" json:"featureFlags" mapstructure:"featureFlags"`
	Status       Status       `yaml:"status" json:"status" mapstructure:"status"`
	Logger       Logger       `yaml:"logger" json:"logger" mapstructure:"logger"`
	Telemetry    Telemetry    `yaml:"telemetry" json:"telemetry" mapstructure:"telemetry"`
	Audit        Audit        `yaml:"audit" json:"audit" mapstructure:"audit"`
}

// FeatureFlags holds configuration for the OpenFeature-based feature flag provider.
type FeatureFlags struct {
	Enabled         bool          `yaml:"enabled" json:"enabled" mapstructure:"enabled" default:"false"`
	FilePath        string        `yaml:"filePath" json:"filePath" mapstructure:"filePath" default:"/etc/featureflags/flags.yaml"`
	PollingInterval time.Duration `yaml:"pollingInterval" json:"pollingInterval" mapstructure:"pollingInterval" default:"60s"`
}

// FeatureGates are a set of key=value pairs that describe service features.
type FeatureGates map[string]bool

func (fg FeatureGates) IsFeatureEnabled(feature string) bool {
	v, ok := fg[feature]
	return ok && v
}

func (fg FeatureGates) Feature(feature string) (bool, error) {
	v, ok := fg[feature]
	if !ok {
		return false, ErrFeatureNotFound
	}

	return v, nil
}

// Application holds minimal application configuration.
type Application struct {
	Name             string            `yaml:"name" json:"name" mapstructure:"name"`
	Environment      string            `yaml:"environment" json:"environment" mapstructure:"environment"`
	Labels           map[string]string `yaml:"labels" json:"labels" mapstructure:"labels"`
	BuildInfo        BuildInfo
	RuntimeBuildInfo *debug.BuildInfo
}

type Status struct {
	Enabled bool `yaml:"enabled" json:"enabled" mapstructure:"enabled"`
	// Status.Address is the address to listen on for status reporting
	Address string `yaml:"address" json:"address" mapstructure:"address" default:":8888"`
	// Timeout defines a timeout duration for all checks
	Timeout time.Duration `yaml:"timeout" json:"timeout" mapstructure:"timeout" default:"10s"`
	// Status.Profiling enables profiling on the status server
	Profiling bool `yaml:"profiling" json:"profiling" mapstructure:"profiling"`
}

// Logger holds the configuration for logging.
type Logger struct {
	Source    bool            `yaml:"source" json:"source" mapstructure:"source"`
	Format    LoggerFormat    `yaml:"format" json:"format" mapstructure:"format" default:"json"`
	Level     string          `yaml:"level" json:"level" mapstructure:"level" default:"info"`
	Formatter LoggerFormatter `yaml:"formatter" json:"formatter" mapstructure:"formatter"`
}

// LoggerTime holds configuration for the time formatting in logs.
type LoggerTime struct {
	Type      LoggerTimeType `yaml:"type" json:"type" mapstructure:"type" default:"unix"`
	Pattern   string         `yaml:"pattern" json:"pattern" mapstructure:"pattern" default:"Mon Jan 02 15:04:05 -0700 2006"`
	Precision string         `yaml:"precision" json:"precision" mapstructure:"precision" default:"1us"`
}

// LoggerFormatter holds the logger formatter configuration.
type LoggerFormatter struct {
	Time   LoggerTime   `yaml:"time" json:"time" mapstructure:"time"`
	Fields LoggerFields `yaml:"fields" json:"fields" mapstructure:"fields"`
}

// LoggerOTel holds configuration for the OpenTelemetry fields.
type LoggerOTel struct {
	TraceID string `yaml:"traceId" json:"traceId" mapstructure:"traceId" default:"traceId"`
	SpanID  string `yaml:"spanId" json:"spanId" mapstructure:"spanId" default:"spanId"`
}

// LoggerFields holds the mapping of log attributes.
type LoggerFields struct {
	Time    string              `yaml:"time" json:"time" mapstructure:"time" default:"time"`
	Error   string              `yaml:"error" json:"error" mapstructure:"error" default:"error"`
	Level   string              `yaml:"level" json:"level" mapstructure:"level" default:"level"`
	Message string              `yaml:"message" json:"message" mapstructure:"message" default:"msg"`
	OTel    LoggerOTel          `yaml:"otel" json:"otel" mapstructure:"otel"`
	Masking LoggerFieldsMasking `yaml:"masking" json:"masking" mapstructure:"masking"`
}

// LoggerFieldsMasking holds configuration for masking log fields.
type LoggerFieldsMasking struct {
	PII   []string          `yaml:"pii" json:"pii" mapstructure:"pii"`
	Other map[string]string `yaml:"other" json:"other" mapstructure:"other"`
}

// Telemetry defines the configuration for telemetry components.
type Telemetry struct {
	DynatraceOneAgent bool   `yaml:"dynatraceOneAgent" json:"dynatraceOneAgent" mapstructure:"dynatraceOneAgent"`
	Traces            Trace  `yaml:"traces" json:"traces" mapstructure:"traces"`
	Metrics           Metric `yaml:"metrics" json:"metrics" mapstructure:"metrics"`
	Logs              Log    `yaml:"logs" json:"logs" mapstructure:"logs"`
}

// Trace defines settings for distributed tracing.
type Trace struct {
	Enabled   bool      `yaml:"enabled" json:"enabled" mapstructure:"enabled"`
	Protocol  Protocol  `yaml:"protocol" json:"protocol" mapstructure:"protocol"`
	Host      SourceRef `yaml:"host" json:"host" mapstructure:"host"`
	URL       string    `yaml:"url" json:"url" mapstructure:"url"`
	SecretRef SecretRef `yaml:"secretRef" json:"secretRef" mapstructure:"secretRef"`
}

// Log defines settings for structured logging export.
type Log struct {
	Enabled   bool      `yaml:"enabled" json:"enabled" mapstructure:"enabled"`
	Protocol  Protocol  `yaml:"protocol" json:"protocol" mapstructure:"protocol"`
	Host      SourceRef `yaml:"host" json:"host" mapstructure:"host"`
	URL       string    `yaml:"url" json:"url" mapstructure:"url"`
	SecretRef SecretRef `yaml:"secretRef" json:"secretRef" mapstructure:"secretRef"`
}

// Metric defines settings for metrics export and Prometheus.
type Metric struct {
	Enabled    bool       `yaml:"enabled" json:"enabled" mapstructure:"enabled"`
	Protocol   Protocol   `yaml:"protocol" json:"protocol" mapstructure:"protocol"`
	Host       SourceRef  `yaml:"host" json:"host" mapstructure:"host"`
	URL        string     `yaml:"url" json:"url" mapstructure:"url"`
	SecretRef  SecretRef  `yaml:"secretRef" json:"secretRef" mapstructure:"secretRef"`
	Prometheus Prometheus `yaml:"prometheus" json:"prometheus" mapstructure:"prometheus"`
}

// SecretRef defines how credentials or certificates are provided.
type SecretRef struct {
	Type     SecretType `yaml:"type" json:"type" mapstructure:"type"`
	MTLS     MTLS       `yaml:"mtls" json:"mtls" mapstructure:"mtls"`
	APIToken SourceRef  `yaml:"apiToken" json:"apiToken" mapstructure:"apiToken"`
	OAuth2   OAuth2     `yaml:"oauth2" json:"oauth2" mapstructure:"oauth2"`
	Basic    BasicAuth  `yaml:"basic" json:"basic" mapstructure:"basic"`
}

// MTLS holds mTLS configuration for audit library.
type MTLS struct {
	Cert    SourceRef `yaml:"cert" json:"cert" mapstructure:"cert"`
	CertKey SourceRef `yaml:"certKey" json:"certKey" mapstructure:"certKey"`

	ServerCA *SourceRef  `yaml:"serverCa" json:"serverCa" mapstructure:"serverCa"`
	RootCAs  []SourceRef `yaml:"rootCAs,omitempty" json:"rootCAs,omitempty" mapstructure:"rootCAs,omitempty"`

	Attributes *TLSAttributes `yaml:"attributes" json:"attributes" mapstructure:"attributes"`
}

type TLSAttributes struct {
	// InsecureSkipVerify controls whether a client verifies the server's
	// certificate chain and host name. If InsecureSkipVerify is true, crypto/tls
	// accepts any certificate presented by the server and any host name in that
	// certificate. In this mode, TLS is susceptible to machine-in-the-middle
	// attacks unless custom verification is used. This should be used only for
	// testing or in combination with VerifyConnection or VerifyPeerCertificate.
	InsecureSkipVerify bool `yaml:"insecureSkipVerify" json:"insecureSkipVerify" mapstructure:"insecureSkipVerify"`
	// ServerName is used to verify the hostname on the returned
	// certificates unless InsecureSkipVerify is given. It is also included
	// in the client's handshake to support virtual hosting unless it is
	// an IP address.
	ServerName string `yaml:"serverName" json:"serverName" mapstructure:"serverName"`

	// SessionTicketsDisabled may be set to true to disable session ticket and
	// PSK (resumption) support. Note that on clients, session ticket support is
	// also disabled if ClientSessionCache is nil.
	SessionTicketsDisabled bool `yaml:"sessionTicketsDisabled" json:"sessionTicketsDisabled" mapstructure:"sessionTicketsDisabled"`

	// DynamicRecordSizingDisabled disables adaptive sizing of TLS records.
	// When true, the largest possible TLS record size is always used. When
	// false, the size of TLS records may be adjusted in an attempt to
	// improve latency.
	DynamicRecordSizingDisabled bool `yaml:"dynamicRecordSizingDisabled" json:"dynamicRecordSizingDisabled" mapstructure:"dynamicRecordSizingDisabled"`

	// AllowTLSRenegotiationOnce enables TLS renegotiation as a client.
	// When true, sets tls.Config.Renegotiation to tls.RenegotiateOnceAsClient,
	// allowing exactly one renegotiation per connection.
	// Default is false (tls.RenegotiateNever).
	AllowTLSRenegotiationOnce bool `yaml:"allowTLSRenegotiationOnce"`
}

// Audit holds the audit log library configuration.
type Audit struct {
	Endpoint string `yaml:"endpoint" json:"endpoint" mapstructure:"endpoint"`

	// Protocol specifies the transport protocol: "http" (default) or "grpc".
	Protocol Protocol `yaml:"protocol" json:"protocol" mapstructure:"protocol"`

	// HTTPClient is used when Protocol is "http" or empty.
	HTTPClient HTTPClient `yaml:"httpClient" json:"httpClient" mapstructure:"httpClient"`

	// GRPCClient is used when Protocol is "grpc".
	GRPCClient *GRPCClient `yaml:"grpcClient" json:"grpcClient" mapstructure:"grpcClient"`

	// Metadata is a YAML string of key-value pairs added to every audit event's metadata map.
	Metadata string `yaml:"metadata" json:"metadata" mapstructure:"metadata"`

	// Deprecated: Use Metadata instead. AdditionalProperties is kept for backward compatibility.
	AdditionalProperties string `yaml:"additionalProperties" json:"additionalProperties" mapstructure:"additionalProperties"`
}

// BasicAuth holds basic auth configuration for audit library.
type BasicAuth struct {
	Username SourceRef `yaml:"username" json:"username" mapstructure:"username"`
	Password SourceRef `yaml:"password" json:"password" mapstructure:"password"`
}

// OAuth2 holds client id and secret auth configuration
type OAuth2 struct {
	URL         *SourceRef        `yaml:"url" json:"url" mapstructure:"url"`
	Credentials OAuth2Credentials `yaml:"credentials" json:"credentials" mapstructure:"credentials"`
	MTLS        *MTLS             `yaml:"mtls" json:"mtls" mapstructure:"mtls"`
}

type OAuth2Credentials struct {
	ClientID SourceRef `yaml:"clientID" json:"clientID" mapstructure:"clientID"`

	AuthMethod OAuth2ClientAuthMethod `yaml:"authMethod" json:"authMethod" mapstructure:"authMethod" default:"post"`

	// Option A: client_secret authentication
	ClientSecret *SourceRef `yaml:"clientSecret,omitempty" json:"clientSecret,omitempty" mapstructure:"clientSecret,omitempty"`

	// Option B: private_key_jwt authentication (RFC 7523)
	ClientAssertionType *SourceRef `yaml:"clientAssertionType,omitempty" json:"clientAssertionType,omitempty" mapstructure:"clientAssertionType,omitempty"`
	ClientAssertion     *SourceRef `yaml:"clientAssertion,omitempty" json:"clientAssertion,omitempty" mapstructure:"clientAssertion,omitempty"`
}

// SourceRef defines a reference to a source for retrieving a value.
type SourceRef struct {
	Source SourceValueType `yaml:"source" json:"source" mapstructure:"source" default:"embedded"`
	Env    string          `yaml:"env" json:"env" mapstructure:"env"`
	File   CredentialFile  `yaml:"file" json:"file" mapstructure:"file"`
	Value  string          `yaml:"value" json:"value" mapstructure:"value"`
}

// CredentialFile describes a file-based credential.
type CredentialFile struct {
	Path     string     `yaml:"path" json:"path" mapstructure:"path"`
	Format   FileFormat `yaml:"format" json:"format" mapstructure:"format"`
	JSONPath string     `yaml:"jsonPath" json:"jsonPath" mapstructure:"jsonPath"`
}

// Prometheus defines configuration for Prometheus integration.
type Prometheus struct {
	Enabled bool `yaml:"enabled" json:"enabled" mapstructure:"enabled"`
}

// GRPCServer specifies the gRPC server configuration e.g. used by the
// business gRPC server if any.
type GRPCServer struct {
	Enabled bool   `yaml:"enabled" json:"enabled" mapstructure:"enabled"`
	Address string `yaml:"address" json:"address" mapstructure:"address" default:":9092"`
	Flags   Flags  `yaml:"flags" json:"flags" mapstructure:"flags"`
	// MaxSendMsgSize returns a ServerOption to set the max message size in bytes the server can send.
	// If this is not set, gRPC uses the default `2147483647`.
	MaxSendMsgSize int `yaml:"maxSendMsgSize" json:"maxSendMsgSize" mapstructure:"maxSendMsgSize" default:"2147483647"`
	// MaxRecvMsgSize returns a ServerOption to set the max message size in bytes the server can receive.
	// If this is not set, gRPC uses the default 4MB.
	MaxRecvMsgSize int `yaml:"maxRecvMsgSize" json:"maxRecvMsgSize" mapstructure:"maxRecvMsgSize" default:"125829120"`
	// MinTime is the minimum amount of time a client should wait before sending
	// a keepalive ping.
	EfPolMinTime time.Duration `yaml:"efPolMinTime" json:"efPolMinTime" mapstructure:"efPolMinTime" default:"180s"` // The current default value is 5 minutes.
	// If true, server allows keepalive pings even when there are no active
	// streams(RPCs). If false, and client sends ping when there are no active
	// streams, server will send GOAWAY and close the connection.
	EfPolPermitWithoutStream bool                 `yaml:"efPolPermitWithoutStream" json:"efPolPermitWithoutStream" mapstructure:"efPolPermitWithoutStream"` // false by default.
	Attributes               GRPCServerAttributes `yaml:"attributes" json:"attributes" mapstructure:"attributes"`
}

type Flags struct {
	// Reflection is a protocol that gRPC servers can use to declare the protobuf-defined APIs.
	// Reflection is used by debugging tools like grpcurl or grpcui.
	// See https://grpc.io/docs/guides/reflection/.
	Reflection bool `yaml:"reflection" json:"reflection" mapstructure:"reflection"`
	Health     bool `yaml:"health" json:"health" mapstructure:"health"`
}

type GRPCServerAttributes struct {
	// MaxConnectionIdle is a duration for the amount of time after which an
	// idle connection would be closed by sending a GoAway. Idleness duration is
	// defined since the most recent time the number of outstanding RPCs became
	// zero or the connection establishment.
	MaxConnectionIdle time.Duration `yaml:"maxConnectionIdle" json:"maxConnectionIdle" mapstructure:"maxConnectionIdle" default:"1800s"` // The current default value is infinity.
	// MaxConnectionAge is a duration for the maximum amount of time a
	// connection may exist before it will be closed by sending a GoAway. A
	// random jitter of +/-10% will be added to MaxConnectionAge to spread out
	// connection storms.
	MaxConnectionAge time.Duration `yaml:"maxConnectionAge" json:"maxConnectionAge" mapstructure:"maxConnectionAge" default:"1800s"` // The current default value is infinity.
	// MaxConnectionAgeGrace is an additive period after MaxConnectionAge after
	// which the connection will be forcibly closed.
	MaxConnectionAgeGrace time.Duration `yaml:"maxConnectionAgeGrace" json:"maxConnectionAgeGrace" mapstructure:"maxConnectionAgeGrace" default:"300s"` // The current default value is infinity.
	// After a duration of this time if the server doesn't see any activity it
	// pings the client to see if the transport is still alive.
	// If set below 1s, a minimum value of 1s will be used instead.
	Time time.Duration `yaml:"time" json:"time" mapstructure:"time" default:"120m"` // The current default value is 2 hours.
	// After having pinged for keepalive check, the server waits for a duration
	// of Timeout and if no activity is seen even after that the connection is
	// closed.
	Timeout time.Duration `yaml:"timeout" json:"timeout" mapstructure:"timeout" default:"20s"` // The current default value is 20 seconds.
}

// GRPCClient specifies the gRPC client configuration e.g. used by the
// gRPC health check client.
type GRPCClient struct {
	Enabled    bool                 `yaml:"enabled" json:"enabled" mapstructure:"enabled"`
	Address    string               `yaml:"address" json:"address" mapstructure:"address"`
	Version    string               `yaml:"version" json:"version" mapstructure:"version" default:"v1"`
	Attributes GRPCClientAttributes `yaml:"attributes" json:"attributes" mapstructure:"attributes"`
	Pool       GRPCPool             `yaml:"pool" json:"pool" mapstructure:"pool"`
	SecretRef  *SecretRef           `yaml:"secretRef" json:"secretRef" mapstructure:"secretRef"`
}

type GRPCPool struct {
	InitialCapacity int           `yaml:"initialCapacity" json:"initialCapacity" mapstructure:"initialCapacity" default:"1"`
	MaxCapacity     int           `yaml:"maxCapacity" json:"maxCapacity" mapstructure:"maxCapacity" default:"1"`
	IdleTimeout     time.Duration `yaml:"idleTimeout" json:"idleTimeout" mapstructure:"idleTimeout" default:"5s"`
	MaxLifeDuration time.Duration `yaml:"maxLifeDuration" json:"maxLifeDuration" mapstructure:"maxLifeDuration" default:"60s"`
}

type GRPCClientAttributes struct {
	//  GRPC KeepaliveTime option
	KeepaliveTime time.Duration `yaml:"keepaliveTime" json:"keepaliveTime" mapstructure:"keepaliveTime" default:"80s"`
	//  GRPC KeepaliveTimeout option
	KeepaliveTimeout time.Duration `yaml:"keepaliveTimeout" json:"keepaliveTimeout" mapstructure:"keepaliveTimeout" default:"40s"`
	// GRPC Methods Retry Options
	Retry GRPCRetry `yaml:"retry" json:"retry" mapstructure:"retry"`
}

type GRPCRetry struct {
	MaxAttempts          int           `yaml:"maxAttempts" json:"maxAttempts" mapstructure:"maxAttempts" default:"3"`
	InitialBackoff       time.Duration `yaml:"initialBackoff" json:"initialBackoff" mapstructure:"initialBackoff" default:"100ms"`
	MaxBackoff           time.Duration `yaml:"maxBackoff" json:"maxBackoff" mapstructure:"maxBackoff" default:"1s"`
	BackoffMultiplier    int           `yaml:"backoffMultiplier" json:"backoffMultiplier" mapstructure:"backoffMultiplier" default:"2"`
	RetryableStatusCodes []string      `yaml:"retryableStatusCodes" json:"retryableStatusCodes" mapstructure:"retryableStatusCodes" default:"[\"UNAVAILABLE\",\"RESOURCE_EXHAUSTED\"]"`
}

func (r GRPCRetry) MarshalJSON() ([]byte, error) {
	type wire struct {
		MaxAttempts          int      `json:"maxAttempts"`
		InitialBackoff       string   `json:"initialBackoff"`
		MaxBackoff           string   `json:"maxBackoff"`
		BackoffMultiplier    int      `json:"backoffMultiplier"`
		RetryableStatusCodes []string `json:"retryableStatusCodes"`
	}

	return json.Marshal(wire{
		MaxAttempts:          r.MaxAttempts,
		InitialBackoff:       fmt.Sprintf("%.3fs", r.InitialBackoff.Seconds()),
		MaxBackoff:           fmt.Sprintf("%.3fs", r.MaxBackoff.Seconds()),
		BackoffMultiplier:    r.BackoffMultiplier,
		RetryableStatusCodes: r.RetryableStatusCodes,
	})
}

type HTTPClient struct {
	Log     bool          `yaml:"log" json:"log" mapstructure:"log"`
	Timeout time.Duration `yaml:"timeout" json:"timeout" mapstructure:"timeout" default:"10s"`

	APIToken            *SourceRef               `yaml:"apiToken" json:"apiToken" mapstructure:"apiToken"`
	BasicAuth           *BasicAuth               `yaml:"basicAuth" json:"basicAuth" mapstructure:"basicAuth"`
	OAuth2Auth          *OAuth2                  `yaml:"oauth2Auth" json:"oauth2Auth" mapstructure:"oauth2Auth"`
	MTLS                *MTLS                    `yaml:"mtls" json:"mtls" mapstructure:"mtls"`
	TransportAttributes *HTTPTransportAttributes `yaml:"transportAttributes" json:"transportAttributes" mapstructure:"transportAttributes"`
	Retry               HTTPRetry                `yaml:"retry" json:"retry" mapstructure:"retry"`
}

type HTTPRetry struct {
	MaxAttempts          int           `yaml:"maxAttempts" json:"maxAttempts" mapstructure:"maxAttempts" default:"3"`
	InitialBackoff       time.Duration `yaml:"initialBackoff" json:"initialBackoff" mapstructure:"initialBackoff" default:"100ms"`
	MaxBackoff           time.Duration `yaml:"maxBackoff" json:"maxBackoff" mapstructure:"maxBackoff" default:"1s"`
	RetryableStatusCodes []int         `yaml:"retryableStatusCodes" json:"retryableStatusCodes" mapstructure:"retryableStatusCodes" default:"[429,500,502,503,504]"`
}

type HTTPTransportAttributes struct {
	// TLSHandshakeTimeout specifies the maximum amount of time to
	// wait for a TLS handshake. Zero means no timeout.
	TLSHandshakeTimeout time.Duration `yaml:"tlsHandshakeTimeout" json:"tlsHandshakeTimeout" mapstructure:"tlsHandshakeTimeout" default:"0s"`

	// DisableKeepAlives, if true, disables HTTP keep-alives and
	// will only use the connection to the server for a single
	// HTTP request.
	//
	// This is unrelated to the similarly named TCP keep-alives.
	DisableKeepAlives bool `yaml:"disableKeepAlives" json:"disableKeepAlives" mapstructure:"disableKeepAlives"`

	// DisableCompression, if true, prevents the Transport from
	// requesting compression with an "Accept-Encoding: gzip"
	// request header when the Request contains no existing
	// Accept-Encoding value. If the Transport requests gzip on
	// its own and gets a gzipped response, it's transparently
	// decoded in the Response.Body. However, if the user
	// explicitly requested gzip it is not automatically
	// uncompressed.
	DisableCompression bool `yaml:"disableCompression" json:"disableCompression" mapstructure:"disableCompression"`

	// MaxIdleConns controls the maximum number of idle (keep-alive)
	// connections across all hosts. Zero means no limit.
	MaxIdleConns int `yaml:"maxIdleConns" json:"maxIdleConns" mapstructure:"maxIdleConns" default:"0"`

	// MaxIdleConnsPerHost, if non-zero, controls the maximum idle
	// (keep-alive) connections to keep per-host. If zero,
	// DefaultMaxIdleConnsPerHost is used.
	MaxIdleConnsPerHost int `yaml:"maxIdleConnsPerHost" json:"maxIdleConnsPerHost" mapstructure:"maxIdleConnsPerHost" default:"0"`

	// MaxConnsPerHost optionally limits the total number of
	// connections per host, including connections in the dialing,
	// active, and idle states. On limit violation, dials will block.
	//
	// Zero means no limit.
	MaxConnsPerHost int `yaml:"maxConnsPerHost" json:"maxConnsPerHost" mapstructure:"maxConnsPerHost" default:"0"`

	// IdleConnTimeout is the maximum amount of time an idle
	// (keep-alive) connection will remain idle before closing
	// itself.
	// Zero means no limit.
	IdleConnTimeout time.Duration `yaml:"idleConnTimeout" json:"idleConnTimeout" mapstructure:"idleConnTimeout" default:"0s"`

	// ResponseHeaderTimeout, if non-zero, specifies the amount of
	// time to wait for a server's response headers after fully
	// writing the request (including its body, if any). This
	// time does not include the time to read the response body.
	ResponseHeaderTimeout time.Duration `yaml:"responseHeaderTimeout" json:"responseHeaderTimeout" mapstructure:"responseHeaderTimeout" default:"0s"`

	// ExpectContinueTimeout, if non-zero, specifies the amount of
	// time to wait for a server's first response headers after fully
	// writing the request headers if the request has an
	// "Expect: 100-continue" header. Zero means no timeout and
	// causes the body to be sent immediately, without
	// waiting for the server to approve.
	// This time does not include the time to send the request header.
	ExpectContinueTimeout time.Duration `yaml:"expectContinueTimeout" json:"expectContinueTimeout" mapstructure:"expectContinueTimeout" default:"0s"`
}

// BuildInfo holds metadata about the build
type BuildInfo struct {
	Component `json:",inline" yaml:",inline" mapstructure:",squash"`

	Components []Component `yaml:"components,omitempty" json:"components,omitempty" mapstructure:"components,omitempty"`
}

type Component struct {
	Branch        string `yaml:"branch,omitempty" json:"branch,omitempty" mapstructure:"branch,omitempty"`
	Org           string `yaml:"org,omitempty" json:"org,omitempty" mapstructure:"org,omitempty"`
	Product       string `yaml:"product,omitempty" json:"product,omitempty" mapstructure:"product,omitempty"`
	Repo          string `yaml:"repo,omitempty" json:"repo,omitempty" mapstructure:"repo,omitempty"`
	SHA           string `yaml:"sha,omitempty" json:"sha,omitempty" mapstructure:"sha,omitempty"`
	Version       string `yaml:"version,omitempty" json:"version,omitempty" mapstructure:"version,omitempty"`
	BundleVersion string `yaml:"bundleVersion,omitempty" json:"bundleVersion,omitempty" mapstructure:"bundleVersion,omitempty"`
	BuildTime     string `yaml:"buildTime,omitempty" json:"buildTime,omitempty" mapstructure:"buildTime,omitempty"`
	WrapperSha    string `yaml:"wrapperSha,omitempty" json:"wrapperSha,omitempty" mapstructure:"wrapperSha,omitempty"`
	WrapperRepo   string `yaml:"wrapperRepo,omitempty" json:"wrapperRepo,omitempty" mapstructure:"wrapperRepo,omitempty"`
	WrapperOrg    string `yaml:"wrapperOrg,omitempty" json:"wrapperOrg,omitempty" mapstructure:"wrapperOrg,omitempty"`
}

// Fips140 holds metadata about the build
type Fips140 struct {
	Version  string `yaml:"version" json:"version" mapstructure:"version"`
	Enabled  bool   `yaml:"enabled" json:"enabled" mapstructure:"enabled"`
	Enforced bool   `yaml:"enforced" json:"enforced" mapstructure:"enforced"`
}

// Version holds metadata about the build
type Version struct {
	BuildInfo `yaml:",inline" json:",inline" mapstructure:",squash"`

	RuntimeBuildInfo *debug.BuildInfo `yaml:"go_build_info,omitempty" json:"go_build_info,omitempty" mapstructure:"go_build_info,omitempty"`
	Fips140          *Fips140         `yaml:"go_fips140_info,omitempty" json:"go_fips140_info,omitempty" mapstructure:"go_fips140_info,omitempty"`
}
