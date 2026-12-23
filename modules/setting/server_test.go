package setting

import (
	"os"
	"testing"

	"gopkg.in/ini.v1"
)

func TestServerAddress(t *testing.T) {
	const separate = "[server]\nHTTP_ADDR=127.0.0.1\nHTTP_PORT=9090\n"
	const absent = "-"
	for _, tc := range []struct{ name, mode, ini, dot, process, want string }{
		{"default", "local", "[log]\n", absent, absent, "127.0.0.1:8080"},
		{"ini", "local", separate, absent, absent, "127.0.0.1:9090"},
		{"portOnly", "local", "[server]\nHTTP_PORT=65535", absent, absent, "127.0.0.1:65535"},
		{"hostOnly", "local", "[server]\nHTTP_ADDR=localhost", absent, absent, "localhost:8080"},
		{"dotenv", "dev", separate, "[::1]:7070", absent, "[::1]:7070"},
		{"process", "production", separate, "[::1]:7070", "127.0.0.1:6060", "127.0.0.1:6060"},
		{"ipv6", "dev", "[server]\nHTTP_ADDR=::1\nHTTP_PORT=1", absent, absent, "[::1]:1"},
		{"emptyProcess", "local", separate, "127.0.0.1:7070", "", ""},
		{"noPort", "local", separate, absent, "127.0.0.1", ""},
		{"combinedINI", "local", "[server]\nHTTP_ADDR=127.0.0.1:9000", absent, absent, ""},
		{"zero", "local", "[server]\nHTTP_PORT=0", absent, absent, ""},
		{"emptyPort", "local", "[server]\nHTTP_PORT=", absent, absent, ""},
		{"overflow", "local", separate, absent, "127.0.0.1:65536", ""},
		{"badMaskedINI", "local", "[server]\nHTTP_PORT=bad", absent, "127.0.0.1:8080", ""},
		{"wildcardDev", "dev", separate, absent, "0.0.0.0:8000", ""},
		{"publicProd", "production", "[server]\nHTTP_ADDR=192.0.2.1", absent, absent, ""},
		{"nameProd", "production", separate, absent, "localhost:8080", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("HTTP_ADDR", tc.process)
			if tc.process == absent {
				if err := os.Unsetenv("HTTP_ADDR"); err != nil {
					t.Fatal(err)
				}
			}
			if tc.dot != absent {
				if err := os.WriteFile(".env", []byte("HTTP_ADDR="+tc.dot+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			env, _, err := readDotEnv()
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := ini.Load([]byte(tc.ini))
			if err != nil {
				t.Fatal(err)
			}
			server, err := loadServerFrom(cfg, env, tc.mode)
			if tc.want == "" {
				if err == nil {
					t.Fatal("accepted invalid address", server)
				}
				t.Log(err)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("host=%s port=%d bind=%s", server.HTTPAddr, server.HTTPPort, server.ListenAddr())
			if server.ListenAddr() != tc.want {
				t.Fatal("expected", tc.want)
			}
		})
	}
}

func TestBadServerDoesNotPublish(t *testing.T) {
	prepareStartup(t)
	if err := InitWorkPathAndCommonConfig(); err != nil {
		t.Fatal(err)
	}
	before, writer := Server, Log.Router.Console
	t.Setenv("HTTP_ADDR", "127.0.0.1:0")
	t.Setenv("APP_ENV", "production")
	if err := InitWorkPathAndCommonConfig(); err == nil {
		t.Fatal("bad port accepted")
	}
	if Server != before || RunMode != "dev" || Log.Router.Console != writer {
		t.Fatal("partial publication")
	}
}
