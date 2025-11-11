package config

import (
	"github.com/kelseyhightower/envconfig"
)

func Environ() (Config, error) {
	cfg := Config{}
	err := envconfig.Process("", &cfg)

	return cfg, err
}

type Config struct {
	Database   Database
	Logging    Logging
	Server     Server
	GrpcServer GrpcServer
	Agent      Agent
}

type Database struct {
	Driver         string `envconfig:"DATABASE_DRIVER"          default:"mysql"`
	Datasource     string `envconfig:"DATABASE_DATASOURCE"      default:"root:password@tcp(localhost:3306)/devops?charset=utf8mb4&parseTime=True&loc=Local"`
	MaxConnections int    `envconfig:"DATABASE_MAX_CONNECTIONS" default:"10"`
	ShowSql        bool   `envconfig:"DATABASE_SHOW_SQL"        default:"false"`
}
type Logging struct {
	Level  string `envconfig:"LOG_LEVEL"  default:"info"`
	Pretty bool   `envconfig:"LOG_PRETTY" default:"false"`
}

type Server struct {
	Host     string `envconfig:"SERVER_HOST" default:"localhost:8080"`
	RootPath string `envconfig:"SERVER_ROOT_PATH" default:"/api/v1"`
}

type GrpcServer struct {
	Host string `envconfig:"GRPC_SERVER_HOST" default:"localhost:9000"`
}

type Agent struct {
	ServerAddr    string `envconfig:"AGENT_SERVER_ADDR"     default:"localhost:9000"`
	Platform      string `envconfig:"AGENT_PLATFORM"        default:"linux"`
	Backend       string `envconfig:"AGENT_BACKEND"         default:"docker"`
	Capacity      int    `envconfig:"AGENT_CAPACITY"        default:"2"`
	WorkspaceDir  string `envconfig:"AGENT_WORKSPACE_DIR"   default:"/tmp/devops-agent"`
	KeepWorkspace bool   `envconfig:"AGENT_KEEP_WORKSPACE"  default:"false"`
}
