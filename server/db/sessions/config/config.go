package config

type Config struct {
	RpcAddr  string `json:"rpc_addr"`
	NodeName string `json:"node_name"`

	LogLevel   string `json:"log_level"`
	NatsAddr   string `json:"nats_addr"`
	NatsStream string `json:"nats_stream"`

	PGConn string `json:"pg_conn"`

	GooseTableName string `json:"goose_table_name"`
}
