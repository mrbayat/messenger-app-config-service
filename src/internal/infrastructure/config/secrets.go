package config

type Secrets struct {
	Postgres PostgresSecrets
	Redis    RedisSecrets
	Otel     OtelSecrets
	GRPC     GRPCSecrets
}

type PostgresSecrets struct {
	PrimaryHost     string `vault:"shared/postgres:POSTGRES_PRIMARY_HOST"`
	PrimaryPort     string `vault:"shared/postgres:POSTGRES_PRIMARY_PORT"`
	PrimaryUser     string `vault:"shared/postgres:POSTGRES_PRIMARY_USER"`
	PrimaryPassword string `vault:"shared/postgres:POSTGRES_PRIMARY_PASSWORD"`
	ReplicaHost     string `vault:"shared/postgres:POSTGRES_REPLICA_HOST"`
	ReplicaPort     string `vault:"shared/postgres:POSTGRES_REPLICA_PORT"`
	ReplicaUser     string `vault:"shared/postgres:POSTGRES_REPLICA_USER"`
	ReplicaPassword string `vault:"shared/postgres:POSTGRES_REPLICA_PASSWORD"`
}

type RedisSecrets struct {
	Host     string `vault:"shared/redis:REDIS_HOST"`
	Port     string `vault:"shared/redis:REDIS_PORT"`
	Password string `vault:"shared/redis:REDIS_PASSWORD"`
	DB       string `vault:"shared/redis:REDIS_DB"`
}

type OtelSecrets struct {
	ExporterOTLPEndpoint string `vault:"shared/otel:OTEL_EXPORTER_OTLP_ENDPOINT"`
	ServiceVersion       string `vault:"shared/otel:OTEL_SERVICE_VERSION"`
}

type GRPCSecrets struct {
	APIKey string `vault:"self/config:GRPC_API_KEY"`
}
