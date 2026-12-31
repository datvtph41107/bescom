package setting

import "gopkg.in/ini.v1"

var (
	HTTPAddr string
	HTTPPort string
)

func loadServerFrom(cfg *ini.File) {
	sec := cfg.Section("server")

	HTTPAddr = sec.Key("HTTP_ADDR").MustString("0.0.0.0")
	HTTPPort = sec.Key("HTTP_PORT").MustString("3000")
}
