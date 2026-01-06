package config

type DBConfig struct {
	MigratorDriver			string
	DB_Username 			string
	DB_PASSWORD 			string
	DB_NAME 				string
	DB_HOST 				string
	DB_PORT 				string
	DB_SSLMODE 				string
	DB_MAX_OPEN_CONNS 		int
	DB_MAX_IDLE_CONNS 		int
	DB_MAX_IDLE_TIME 		int
	DB_MAX_LIFETIME 		int
	DB_MAX_CONN_WAIT_TIME	int
	DB_MAX_CONN_LIFETIME	int
	DB_MAX_CONN_IDLE_TIME	int
}