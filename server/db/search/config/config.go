package config

type Config struct {
	NodeName string `json:"node_name"`
	RpcAddr  string `json:"rpc_addr"`

	LogLevel string `json:"log_level"`

	PGConn         string `json:"pg_conn"`
	GooseTableName string `json:"goose_table_name"`
}
