package commongrpc

import (
	"encoding/json"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"

	"github.com/openkcm/common-sdk/pkg/commoncfg"
	"github.com/openkcm/common-sdk/pkg/grpcpool"
	"github.com/openkcm/common-sdk/pkg/otlp"
)

var (
	// ErrEmptyAddress is returned when the gRPC client configuration
	// does not specify a target address.
	ErrEmptyAddress = errors.New("grpc address is empty")

	// ErrUnsupportedSecretType is returned when a provided SecretRef
	// type is not supported for creating transport credentials.
	ErrUnsupportedSecretType = errors.New("unsupported secret type")
)

// PooledClient is an interface that clients must implement to support
// connection pooling. The SetPool method is called by NewPooledClient
// with a configured grpcpool.Pool.
type PooledClient interface {
	SetPool(pool *grpcpool.Pool)
}

// NewPooledClient initializes a pooled gRPC client based on the provided
// configuration. It applies transport security, keepalive parameters,
// OpenTelemetry stats handlers, retry mechanism and any custom dial options.
//
// The client must implement the PooledClient interface to accept the
// created pool. The function returns an error if the configuration is invalid
// or if the pool cannot be created.
//
// Each pooled connection reads the mTLS credentials when it is created, so
// connections replaced by the pool pick up rotated files.
//
// Example:
//
//	err := commongrpc.NewPooledClient(myClient, cfg)
func NewPooledClient(client PooledClient, cfg *commoncfg.GRPCClient, dialOptions ...grpc.DialOption) error {
	clientPool, err := grpcpool.New(
		func() (*grpc.ClientConn, error) {
			return NewClient(cfg, dialOptions...)
		},
		grpcpool.WithInitialCapacity(cfg.Pool.InitialCapacity),
		grpcpool.WithMaxCapacity(cfg.Pool.MaxCapacity),
		grpcpool.WithIdleTimeout(cfg.Pool.IdleTimeout),
		grpcpool.WithMaxLifeDuration(cfg.Pool.MaxLifeDuration),
	)
	if err != nil {
		return err
	}

	client.SetPool(clientPool)

	return nil
}

// NewClient creates a single gRPC client connection without pooling.
// It configures transport credentials, keepalive parameters, telemetry
// stats handlers, retry mechanism and applies any custom dial options.
//
// Like grpc.NewClient, it does not connect: the connection is established on
// the first RPC, so dial options that wait for a connection, such as
// grpc.WithBlock, have no effect. It returns an error if the configuration is
// invalid or the credentials cannot be loaded.
//
// The mTLS credentials are read once; to follow certificate rotation on
// disk, use NewDynamicClientConn.
//
// Example:
//
//	conn, err := commongrpc.NewClient(cfg)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer conn.Close()
func NewClient(cfg *commoncfg.GRPCClient, dialOptions ...grpc.DialOption) (*grpc.ClientConn, error) {
	if cfg.Address == "" {
		return nil, ErrEmptyAddress
	}

	creds, err := computeTransportCredentials(cfg)
	if err != nil {
		return nil, err
	}

	return newClient(cfg, creds, dialOptions...)
}

// newClient creates a gRPC client connection to cfg.Address with the given
// transport credentials, keepalive parameters, telemetry stats handler and
// custom dial options.
func newClient(cfg *commoncfg.GRPCClient, creds credentials.TransportCredentials, dialOptions ...grpc.DialOption) (*grpc.ClientConn, error) {
	opts := make([]grpc.DialOption, 0, 3+len(dialOptions))
	opts = append(opts,
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:    cfg.Attributes.KeepaliveTime,
			Timeout: cfg.Attributes.KeepaliveTimeout,
		}),
		grpc.WithStatsHandler(otlp.NewClientHandler()),
		grpc.WithTransportCredentials(creds),
	)
	opts = append(opts, dialOptions...)

	sc, err := buildServiceConfig(cfg.Attributes)
	if err != nil {
		return nil, err
	} else if sc != "" {
		opts = append(opts, grpc.WithDefaultServiceConfig(sc))
	}

	return grpc.NewClient(cfg.Address, opts...)
}

func buildServiceConfig(r commoncfg.GRPCClientAttributes) (string, error) {
	if r.Retry.MaxAttempts <= 0 {
		return "", nil
	}

	type methodConfig struct {
		Name        []struct{}          `json:"name"`
		RetryPolicy commoncfg.GRPCRetry `json:"retryPolicy"`
	}

	type serviceConfig struct {
		MethodConfig []methodConfig `json:"methodConfig"`
	}

	b, err := json.Marshal(serviceConfig{
		MethodConfig: []methodConfig{{
			Name:        []struct{}{{}}, // wildcard: applies to all methods
			RetryPolicy: r.Retry,
		}},
	})
	if err != nil {
		return "", err
	}

	return string(b), nil
}

// computeTransportCredentials determines the appropriate gRPC
// transport credentials based on the provided client configuration.
//
// Supported secret types are:
//   - InsecureSecretType: uses insecure transport credentials.
//   - MTLSSecretType: loads mutual TLS configuration from secret refs.
//
// Returns ErrUnsupportedSecretType if the type is not recognized.
func computeTransportCredentials(cfg *commoncfg.GRPCClient) (credentials.TransportCredentials, error) {
	creds := insecure.NewCredentials()

	if cfg.SecretRef == nil {
		return creds, nil
	}

	switch cfg.SecretRef.Type {
	case commoncfg.InsecureSecretType:
		creds = insecure.NewCredentials()
	case commoncfg.MTLSSecretType:
		tlsConfig, err := commoncfg.LoadMTLSConfig(&cfg.SecretRef.MTLS)
		if err != nil {
			return nil, err
		}

		creds = credentials.NewTLS(tlsConfig)
	default:
		return nil, ErrUnsupportedSecretType
	}

	return creds, nil
}
