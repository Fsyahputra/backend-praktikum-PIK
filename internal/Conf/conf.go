package Conf

import "time"

type Db struct {
	DbUrl        string
	MaxIdleConns int
	MaxOpenConns int
	MaxIdeltime  string
}
type WebAppConf struct {
	Server Server
	Auth   Auth
}

type Server struct {
	Port int
	Host string
}

type Auth struct {
	AccesKey   string
	RefreshKey string
	ExpireTime time.Time
}
