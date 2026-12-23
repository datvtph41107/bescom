package setting

import (
	"errors"
	"fmt"
	"net"
	"strconv"

	"gopkg.in/ini.v1"
)

// ServerSettings describes the TCP bind endpoint, not a public URL.
type ServerSettings struct {
	HTTPAddr string // Unbracketed IP, or localhost in local mode.
	HTTPPort uint16
}

func (s ServerSettings) ListenAddr() string {
	return net.JoinHostPort(s.HTTPAddr, strconv.Itoa(int(s.HTTPPort)))
}

func loadServerFrom(cfg *ini.File, env envValues, mode string) (ServerSettings, error) {
	host, port := "127.0.0.1", "8080"
	if sec, err := cfg.GetSection("server"); err == nil {
		if key, err := sec.GetKey("HTTP_ADDR"); err == nil {
			host = key.String()
		}
		if key, err := sec.GetKey("HTTP_PORT"); err == nil {
			port = key.String()
		}
	}
	// Validate configured values even when the deployment overrides them.
	server, err := parseEndpoint(host, port)
	if err != nil {
		return ServerSettings{}, fmt.Errorf("[server]: %w", err)
	}
	// BESCOM's existing environment key is a complete endpoint.
	if addr, ok := env.lookup("HTTP_ADDR"); ok {
		host, port, err = net.SplitHostPort(addr)
		if err != nil {
			return ServerSettings{}, errors.New("HTTP_ADDR must be host:port (IPv6: [::1]:8080)")
		}
		server, err = parseEndpoint(host, port)
		if err != nil {
			return ServerSettings{}, fmt.Errorf("HTTP_ADDR environment: %w", err)
		}
	}
	if mode != "local" && !net.ParseIP(server.HTTPAddr).IsLoopback() {
		return ServerSettings{}, errors.New("dev and production require a loopback IP behind the same-host reverse proxy")
	}
	return server, nil
}

func parseEndpoint(host, port string) (ServerSettings, error) {
	if net.ParseIP(host) == nil && host != "localhost" {
		return ServerSettings{}, errors.New("host must be an IP address or localhost")
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return ServerSettings{}, errors.New("port must be a decimal number from 1 to 65535")
	}
	return ServerSettings{HTTPAddr: host, HTTPPort: uint16(n)}, nil
}
