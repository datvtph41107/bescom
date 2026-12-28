package setting

import "gopkg.in/ini.v1"

// HTTPAddr keeps the local web server on IPv4 loopback.
const HTTPAddr = "127.0.0.1"

// HTTPPort is the TCP port passed to the web listener.
var HTTPPort string

func loadServerFrom(cfg *ini.File) {
	sec := cfg.Section("server")
	HTTPPort = sec.Key("HTTP_PORT").MustString("8080")
}
