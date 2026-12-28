package setting

import (
	"testing"

	"gopkg.in/ini.v1"
)

func TestLoadServerFrom(t *testing.T) {
	for _, tc := range []struct {
		name, data, want string
	}{
		{"override", "[server]\nHTTP_PORT = 9090", "9090"},
		{"missing section", "[other]\nHTTP_PORT = 9090", "8080"},
		{"missing key", "[server]", "8080"},
		{"empty value", "[server]\nHTTP_PORT =", "8080"},
		{"system port", "[server]\nHTTP_PORT = 0", "0"},
		{"listener resolves port", "[server]\nHTTP_PORT = 65536", "65536"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := HTTPPort
			t.Cleanup(func() { HTTPPort = original })

			cfg, err := ini.Load([]byte(tc.data))
			if err != nil {
				t.Fatal(err)
			}
			loadServerFrom(cfg)
			if HTTPPort != tc.want {
				t.Fatalf("HTTPPort = %q, want %q", HTTPPort, tc.want)
			}
		})
	}
}
