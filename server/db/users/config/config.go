package config

type Config struct {
	NodeName               string          `json:"node_name"`
	RpcAddr                string          `json:"rpc_addr"`

	RaftServers            []string        `json:"raft_servers"`
	RaftLogLevel           string          `json:"raft_log_level"`
	LogLevel               string          `json:"log_level"`
	NatsAddr               string          `json:"nats_addr"`

	RaftBootstrap          bool            `json:"raft_bootstrap"`
	DataPath               string          `json:"data_path"`
	PGConn                 string          `json:"pg_conn"`
	TableName              string          `json:"table_name"`
	CookieDomain           string          `json:"cookie_domain"`
	GooseTableName         string          `json:"goose_table_name"`
}
