// Package commongrpc provides helpers for creating and managing gRPC servers and clients,
// with support for keepalive configuration, OpenTelemetry instrumentation, reflection,
// health checks, connection pooling, and secure or insecure transport credentials (including mTLS).
//
// This package is designed to integrate with the common configuration model (commoncfg),
// connection pooling (grpcpool), and OpenTelemetry stats handlers (otlp). It enables easy setup
// of production-ready gRPC servers and clients with best practices for observability,
// connection management, and security.
//
// # Example usage (Server)
//
//	cfg := &commoncfg.GRPCServer{
//	    // ... set fields ...
//	    Flags: commoncfg.Flags{
//	        Reflection: true,
//	        Health:     true,
//	    },
//	}
//	grpcServer := commongrpc.NewServer(context.Background(), cfg)
//	// Register your services on grpcServer
//	grpcServer.Serve(lis)
//
// # Example usage (Client)
//
//	cfg := &commoncfg.GRPCClient{
//	    Address: "localhost:50051",
//	    Pool: commoncfg.GRPCPool{
//	        InitialCapacity: 2,
//	        MaxCapacity:     10,
//	    },
//	    Attributes: commoncfg.GRPCClientAttributes{
//	        KeepaliveTime:    10 * time.Second,
//	        KeepaliveTimeout: 5 * time.Second,
//	    },
//	    SecretRef: &commoncfg.SecretRef{
//	        Type: commoncfg.MTLSSecretType,
//	        MTLS: commoncfg.MTLS{ /* sources of the certificate, key and CAs */ },
//	    },
//	}
//
//	// A single connection whose mTLS credentials follow rotation on disk
//	conn, err := commongrpc.NewDynamicClientConn(cfg, 2*time.Second)
//	if err != nil {
//	    log.Fatalf("failed to create the client: %v", err)
//	}
//	defer conn.Close()
//	client := pb.NewMyServiceClient(conn)
//
//	// Or a pooled client
//	myClient := NewMyServiceClient()
//	if err := commongrpc.NewPooledClient(myClient, cfg); err != nil {
//	    log.Fatalf("failed to init client: %v", err)
//	}
//
// # Features
//
//   - Configurable keepalive enforcement and server/client parameters
//   - Maximum receive message size (server)
//   - OpenTelemetry stats handler integration
//   - Optional gRPC reflection service (server)
//   - Optional gRPC health service (server)
//   - Connection pooling for clients
//   - Secure (mTLS) and insecure transport credentials, with mTLS credentials
//     that follow certificate rotation on disk (NewDynamicClientConn)
//
// # Functions
//
//   - NewServer: Creates and configures a new gRPC server instance.
//   - NewClient: Creates a single gRPC client connection whose mTLS
//     credentials are read once.
//   - NewDynamicClientConn: Creates a single gRPC client connection whose mTLS
//     credentials are reloaded when their files change (see DynamicClientConn).
//   - NewPooledClient: Initializes a pooled gRPC client.
package commongrpc
