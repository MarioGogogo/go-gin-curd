package config

type MySQLConfig struct {
	Host     string `json:"host"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"db_name"`
}

type PgSQLConfig struct {
	Host     string `json:"host"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"db_name"`
}

type AppConfig struct {
	Version string      `json:"version"`
	Lang    string      `json:"lang"`
	PgSQL1  PgSQLConfig `json:"pgsql1"`
}

var DefaultConfig = AppConfig{
	Version: "go1.26 (当前版本go1.26)",
	Lang:    "简体中文",
	PgSQL1: PgSQLConfig{
		Host:     "43.134.31.40:5432",
		User:     "postgres",
		Password: "",
		DBName:   "go_gin_curd",
	},
}
