package setting

import (
	"fmt"
	"net"
	"strconv"

	"gopkg.in/ini.v1"
)

type Server struct {
	HTTPPort int
}

// ListenAddr keeps the local web server on IPv4 loopback.
func (s Server) ListenAddr() string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(s.HTTPPort))
}

func loadServerFrom(cfg *ini.File) (Server, error) {
	section, err := cfg.GetSection("server")
	if err != nil {
		return Server{}, fmt.Errorf("missing [server] in %q", configFile)
	}
	key, err := section.GetKey("HTTP_PORT")
	if err != nil {
		return Server{}, fmt.Errorf("missing [server] HTTP_PORT in %q", configFile)
	}

	port, err := strconv.Atoi(key.String())
	if err != nil || port < 1 || port > 65535 {
		return Server{}, fmt.Errorf("[server] HTTP_PORT must be an integer from 1 to 65535")
	}

	return Server{HTTPPort: port}, nil
}
