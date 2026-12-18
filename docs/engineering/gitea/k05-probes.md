# Phụ lục · Tái lập hai bộ thử K05 ngoài ứng dụng

[Kết quả và giới hạn](evidence.md) · Chỉ dùng checkout thử nghiệm chứa hai commit đã ghim. Không cần thay đổi file trong dự án. Mỗi bộ bên dưới dùng một thư mục trống riêng. Lưu từng khối theo tên file, dùng Bash, Git, Python 3 và Go 1.27.1 hỗ trợ race detector. Mã thử đặc tả hành vi hiện có. Các bước lấy file bằng git show dành cho người có checkout đầy đủ. Lần chạy trong checkpoint dùng bản trích từ cùng revision.

<a id="writer"></a>
## K05.01 · ResponseWriter

Dùng hai checkout có đủ object Git. Chạy `bash reproduce.sh /path/to/gitea /path/to/bescom`. Script tạo module tạm và xác minh checksum.

### go.mod

```text
module gitea.dev

go 1.27.1
```

### comparison_test.go

```go
package probe

import (
	"errors"
	"fmt"
	b "gitea.dev/bescom/context"
	g "gitea.dev/services/context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/textproto"
	"testing"
	"time"
)

type writer interface {
	http.ResponseWriter
	http.Flusher
	WrittenStatus() int
	WrittenSize() int
}
type result struct {
	status, size, hooks int
	writeErr            bool
}
type want struct {
	tracked, final, hooks, bytes int
	body                         string
	writeErr                     bool
	readErr                      bool
}

func TestHTTP1(t *testing.T) {
	// Expectations describe the observed implementation, not the desired CB-06 contract.
	cases := []struct {
		scenario      string
		gitea, bescom want
	}{
		{"normal", want{201, 201, 1, 2, "ok", false, false}, want{201, 201, 1, 2, "ok", false, false}},
		{"implicit", want{200, 200, 1, 2, "ok", false, false}, want{200, 200, 1, 2, "ok", false, false}},
		{"early_hints_then_403", want{103, 200, 1, 0, "", false, false}, want{403, 403, 1, 0, "", false, false}},
		{"flush_only", want{0, 200, 0, 0, "", false, false}, want{200, 200, 1, 0, "", false, false}},
		{"exceed_content_length", want{0, 200, 1, 0, "", true, true}, want{200, 200, 1, 0, "", true, true}},
		{"hook_reentry_bounded", want{403, 403, 2, 0, "", false, false}, want{403, 403, 1, 0, "", false, false}},
		{"no_write", want{0, 200, 0, 0, "", false, false}, want{0, 200, 0, 0, "", false, false}},
	}
	for _, tc := range cases {
		for _, impl := range []string{"Gitea", "BESCOM"} {
			t.Run(tc.scenario+"/"+impl, func(t *testing.T) {
				expected := tc.gitea
				if impl == "BESCOM" {
					expected = tc.bescom
				}
				done := make(chan result, 1)
				server := httptest.NewServer(http.HandlerFunc(func(raw http.ResponseWriter, _ *http.Request) {
					var w writer
					var res result
					before := func(h http.ResponseWriter) {
						res.hooks++
						h.Header().Set("X-Probe", "yes")
						// A single bounded re-entry. Never recurse indefinitely.
						if tc.scenario == "hook_reentry_bounded" && res.hooks == 1 {
							h.WriteHeader(403)
						}
					}
					if impl == "Gitea" {
						x := g.WrapResponseWriter(raw)
						if g.WrapResponseWriter(x) != x {
							t.Error("wrapper not reused")
						}
						x.Before(func(y g.ResponseWriter) { before(y) })
						w = x
					} else {
						x := b.WrapResponseWriter(raw)
						if b.WrapResponseWriter(x) != x {
							t.Error("wrapper not reused")
						}
						x.Before(func(y b.ResponseWriter) { before(y) })
						w = x
					}
					switch tc.scenario {
					case "normal":
						w.WriteHeader(201)
						w.WriteHeader(500)
						_, _ = w.Write([]byte("ok"))
					case "implicit":
						_, _ = w.Write([]byte("ok"))
					case "early_hints_then_403":
						w.WriteHeader(103)
						w.WriteHeader(403)
					case "flush_only":
						w.Flush()
					case "exceed_content_length":
						w.Header().Set("Content-Length", "1")
						_, err := w.Write([]byte("xx"))
						res.writeErr = errors.Is(err, http.ErrContentLength)
					case "hook_reentry_bounded":
						w.WriteHeader(200)
					case "no_write":
					}
					res.status = w.WrittenStatus()
					res.size = w.WrittenSize()
					done <- res
				}))
				defer server.Close()
				client := server.Client()
				client.Timeout = 3 * time.Second
				req, _ := http.NewRequest("GET", server.URL, nil)
				hints := make(chan int, 4)
				trace := &httptrace.ClientTrace{Got1xxResponse: func(code int, _ textproto.MIMEHeader) error { hints <- code; return nil }}
				resp, err := client.Do(req.WithContext(httptrace.WithClientTrace(req.Context(), trace)))
				if err != nil {
					t.Fatal(err)
				}
				data, readerr := io.ReadAll(resp.Body)
				resp.Body.Close()
				res := <-done
				got := want{res.status, resp.StatusCode, res.hooks, res.size, string(data), res.writeErr, errors.Is(readerr, io.ErrUnexpectedEOF)}
				if readerr != nil && !got.readErr {
					t.Fatal(readerr)
				}
				if tc.scenario == "early_hints_then_403" {
					if len(hints) != 1 || <-hints != 103 {
						t.Fatal("no 103")
					}
				}
				t.Logf("tracked=%d final=%d hooks=%d size=%d body=%q writeErrContentLength=%t readErr=%v hintsCase=%t", got.tracked, got.final, got.hooks, got.bytes, got.body, got.writeErr, readerr, tc.scenario == "early_hints_then_403")
				if got != expected {
					t.Errorf("unexpected %+v want %+v", got, expected)
				}
			})
		}
	}
}

func TestIngressComposition(t *testing.T) {
	// Hypothetical composition of the parallel wrapper over ingress, not a live route.
	for _, layer := range []bool{false, true} {
		t.Run(fmt.Sprintf("ingress_%t", layer), func(t *testing.T) {
			type mark struct {
				status    int
				hooked    bool
				supported bool
			}
			done := make(chan mark, 1)
			server := httptest.NewServer(http.HandlerFunc(func(raw http.ResponseWriter, _ *http.Request) {
				if layer {
					raw = &responseStatus{ResponseWriter: raw}
				}
				_, canFlush := raw.(http.Flusher)
				w := b.WrapResponseWriter(raw)
				hooked := false
				w.Before(func(x b.ResponseWriter) { hooked = true })
				w.Flush()
				done <- mark{w.WrittenStatus(), hooked, canFlush}
				w.WriteHeader(409)
			}))
			defer server.Close()
			cl := server.Client()
			cl.Timeout = 3 * time.Second
			resp, err := cl.Get(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			m := <-done
			t.Logf("underlyingFlusher=%t trackedAtFlush=%d hookAtFlush=%t clientAfterAttempted409=%d", m.supported, m.status, m.hooked, resp.StatusCode)
			if layer && (m.supported || m.status != 0 || m.hooked || resp.StatusCode != 409) {
				t.Error("unexpected layered behavior")
			}
			if !layer && (!m.supported || m.status != 200 || !m.hooked || resp.StatusCode != 200) {
				t.Error("unexpected direct behavior")
			}
		})
	}
}
```

### sources.sha256

```text
7e3d5e9bfdb15090c39231b006a006374bf1c4db13e26ccd14451f0bce495c1f  services/context/response.go
c0706ce1515f11fda08987581f232be7399d56afacad761e65859bfd631c9555  modules/web/types/response.go
1360e78efb127c8ee0f06e56b20fb8840c877e9714cee7864c054dd19e91eb52  bescom/context/response.go
1ec9baff724ce0122a37b5b08a7dc7358b85e49385a19d598dfe632d82256a41  ingress_extract_test.go
```

### reproduce.sh

```bash
#!/usr/bin/env bash
set -eu
if [ "$#" -ne 2 ]; then
    echo 'Usage: bash reproduce.sh /path/to/gitea /path/to/bescom' >&2
    exit 2
fi
GITEA="$(cd "$1" && pwd)"
BESCOM="$(cd "$2" && pwd)"
HERE="$(cd "$(dirname "$0")" && pwd)"
G=fab4e500b9f56b928569a22847f72e62b1bd2c11
B=12400418e183cf7e9106b97b2b606f97f2ead676
work="$(mktemp -d)"
echo "Temporary test module: $work"
cd "$work"
mkdir -p services/context modules/web/types bescom/context
cp "$HERE"/{comparison_test.go,go.mod,sources.sha256} .
git -C "$GITEA" show "$G:services/context/response.go" > services/context/response.go
git -C "$GITEA" show "$G:modules/web/types/response.go" > modules/web/types/response.go
git -C "$BESCOM" show "$B:services/context/response.go" > bescom/context/response.go
git -C "$BESCOM" show "$B:ingress.go" > ingress.source
{
    printf 'package probe\nimport "net/http"\n'
    sed -n '15,32p' ingress.source
} > ingress_extract_test.go
sha256sum -c sources.sha256
export GOMAXPROCS=4 GOTOOLCHAIN=local GOPROXY=off
go version
go test -race -count=1 -v .
go test -race -count=10 -shuffle=on .
```

<a id="dispatch"></a>
## K05.02 · Điều phối

Đặt hai file cùng thư mục. Chi và dependency Go cần có sẵn hoặc tải được. Dùng các lệnh sau trong thư mục này.

```bash
set -e
d=$(python3 prepare.py /path/to/gitea /path/to/bescom)
cd "$d"
go test -mod=readonly -race -count=1 -v ./modules/web
go test -mod=readonly -race -count=10 -shuffle=on -v ./modules/web
```

### prepare.py

```python
"""Build an isolated offline module. Read pinned source without editing either checkout."""
from pathlib import Path
import sys,subprocess,tempfile,shutil
pins=['fab4e500b9f56b928569a22847f72e62b1bd2c11','12400418e183cf7e9106b97b2b606f97f2ead676']
roots=[Path(x).resolve() for x in sys.argv[1:3]]
kit=Path(__file__).resolve().parent
local='--extracted' in sys.argv
def read(i,p):
 if local: return (roots[i]/p).read_text()
 return subprocess.check_output(['git','-C',str(roots[i]),'show',pins[i]+':'+p]).decode()
t=Path(tempfile.mkdtemp(prefix='k0502-'))
def put(p,c):
 f=t/p;f.parent.mkdir(exist_ok=True,parents=True);f.write_text(c)
for p in ["modules/web/handler.go","modules/web/routemock.go","modules/web/types/response.go","modules/web/types/premiddleware.go","modules/web/routing/funcinfo.go","services/context/response.go"]: put(p,read(0,p))
r=read(0,"modules/web/router.go").splitlines(True)
put("modules/web/route_extract.go",'''// Copyright 2020 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
package web
import (
"net/http"
"reflect"
"strings"
"gitea.dev/modules/web/types"
"github.com/go-chi/chi/v5"
)
'''+''.join(r[66:188]+r[210:214]))
put("modules/log/probe.go",'''package log
func Stack(int)string{return ""}
func Error(string,...any){}
''')
put("modules/web/routing/probe.go",'''package routing
import "context"
func RecordFuncInfo(context.Context,*FuncInfo) func(){return func(){}}
''')
put("modules/setting/probe.go",'''package setting
const IsInTesting = false
''')
put("go.mod",'''module gitea.dev

go 1.27.1

require (
 github.com/go-chi/chi/v5 v5.5.0
 github.com/datvtph41107/bescom v0.0.0
 github.com/mattn/go-isatty v0.0.24
 golang.org/x/sys v0.50.0
)
replace github.com/datvtph41107/bescom => ./bescom
''')
put('bescom/go.mod','module github.com/datvtph41107/bescom\n\ngo 1.27.1\n')
put('go.sum',''.join(x for x in read(1,'go.sum').splitlines(True) if x.startswith(('github.com/go-chi/chi/v5 ','github.com/mattn/go-isatty ','golang.org/x/sys '))))
for d in ['modules/reqctx','modules/util','modules/httplib','modules/log','services/context','routers/common']:
 if local: names=[f.name for f in (roots[1]/d).glob('*.go')]
 else: names=subprocess.check_output(['git','-C',str(roots[1]),'ls-tree','--name-only',pins[1]+':'+d]).decode().splitlines()
 for name in names:
  if name.endswith('.go') and not name.endswith('_test.go'):put('bescom/'+d+'/'+name,read(1,d+'/'+name))
shutil.copy(kit/'chain_test.go', t/'modules/web/chain_test.go')
print(t)
```

### chain_test.go

```go
package web

import (
	"context"
	"fmt"
	"gitea.dev/modules/web/types"
	gc "gitea.dev/services/context"
	"github.com/datvtph41107/bescom/routers/common"
	bc "github.com/datvtph41107/bescom/services/context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

type probeKey struct{}
type probeContext struct{ *gc.Response }

func resetProviders(t *testing.T) {
	old := responseStatusProviders
	responseStatusProviders = map[reflect.Type]func(*http.Request) types.ResponseStatusProvider{}
	t.Cleanup(func() { responseStatusProviders = old })
}
func TestDispatch(t *testing.T) {
	resetProviders(t)
	lookups := 0
	RegisterResponseStatusProvider[*probeContext](func(r *http.Request) types.ResponseStatusProvider {
		lookups++
		return r.Context().Value(probeKey{}).(*probeContext)
	})
	for _, tc := range []struct {
		mode  string
		want  int
		calls int
	}{
		{"silent_return", 202, 1}, {"header_only", 202, 1}, {"write_403", 403, 0}, {"write_body", 200, 0}, {"write_204", 204, 0},
		{"early_hints", 103, 0}, {"flush_first", 200, 1},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			lookups = 0
			n := 0
			rt := NewRouter()
			var original *probeContext
			rt.AfterRouting(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					original = &probeContext{gc.WrapResponseWriter(w)}
					next.ServeHTTP(original.Response, r.WithContext(context.WithValue(r.Context(), probeKey{}, original)))
				})
			})
			gate := func(c *probeContext) {
				if c != original {
					t.Fatal("different context in gate")
				}
				switch tc.mode {
				case "silent_return":
					return
				case "header_only":
					c.Header().Set("X-Probe", "yes")
				case "write_403":
					c.WriteHeader(403)
				case "write_body":
					_, _ = c.Write([]byte("x"))
				case "write_204":
					c.WriteHeader(204)
				case "early_hints":
					c.WriteHeader(103)
				case "flush_first":
					c.Flush()
				}
			}
			rt.Group("/probe", func() {
				rt.Get("/items", func(c *probeContext) {
					n++
					if c != original {
						t.Fatal("different context in endpoint")
					}
					c.WriteHeader(202)
				})
			}, gate)
			if lookups != 0 || n != 0 {
				t.Fatal("runtime lookup or endpoint executed in pre-check")
			}
			rec := httptest.NewRecorder()
			rt.chiRouter.ServeHTTP(rec, httptest.NewRequest("GET", "/probe/items", nil))
			t.Logf("lookups=%d endpoint=%d providerAfterChain=%d recorderFirstCode=%d", lookups, n, original.WrittenStatus(), rec.Code)
			if n != tc.calls || rec.Code != tc.want || lookups != 1+n {
				t.Fail()
			}
		})
	}
}
func TestNativeFactory(t *testing.T) {
	for _, tc := range []struct {
		mode        string
		write, call bool
	}{
		{"no_next", false, false}, {"next", false, true}, {"write_403_return", true, false}, {"write_403_then_next", true, true},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			rt := NewRouter()
			n := 0
			rt.AfterRouting(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if tc.write {
						w.WriteHeader(403)
					}
					if tc.call {
						next.ServeHTTP(w, r)
					}
				})
			})
			rt.Get("/probe", func(w http.ResponseWriter, r *http.Request) { n++ })
			rec := httptest.NewRecorder()
			rt.chiRouter.ServeHTTP(rec, httptest.NewRequest("GET", "/probe", nil))
			t.Logf("endpoint=%d recorderFirstCode=%d", n, rec.Code)
			if (tc.call && n != 1) || (!tc.call && n != 0) || (tc.write && rec.Code != 403) {
				t.Fail()
			}
		})
	}
}
func TestBESCOM(t *testing.T) {
	resetProviders(t)
	RegisterResponseStatusProvider[*bc.APIContext](func(r *http.Request) types.ResponseStatusProvider { return bc.GetAPIContext(r) })
	for _, tc := range []struct {
		mode    string
		adapter bool
		write   bool
		calls   int
	}{
		{"explicit_allow", false, false, 1}, {"explicit_return", false, false, 0}, {"explicit_403", false, true, 0}, {"test_adapter_return", true, false, 1}, {"test_adapter_403", true, true, 0},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			n := 0
			end := func(c *bc.APIContext) { n++; c.Status(202) }
			check := func(c *bc.APIContext) {
				if tc.write {
					c.Status(403)
				}
				return
			}
			var handler http.Handler
			if tc.adapter {
				rt := NewRouter()
				rt.AfterRouting(common.RequestContextHandler(), bc.APIContexter())
				rt.Get("/probe", check, end)
				handler = rt.chiRouter
			} else {
				next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { end(bc.GetAPIContext(r)) })
				handler = common.RequestContextHandler()(bc.APIContexter()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if tc.mode != "explicit_allow" {
						check(bc.GetAPIContext(r))
						return
					}
					next.ServeHTTP(w, r)
				})))
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest("GET", "/probe", nil))
			t.Logf("endpoint=%d recorderCode=%d", n, rec.Code)
			if n != tc.calls || tc.write && rec.Code != 403 || tc.calls == 1 && rec.Code != 202 {
				t.Fail()
			}
		})
	}
}
func TestChecks(t *testing.T) {
	resetProviders(t)
	for _, tc := range []struct {
		mode   string
		h      any
		reason string
	}{
		{"request_only", func(*http.Request) {}, "at least one ResponseStatusProvider"},
		{"returns_error", func(http.ResponseWriter) error { return nil }, "no return value"},
		{"unregistered", func(*probeContext) {}, "unsupported argument type"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			defer func() {
				v := recover()
				t.Logf("precheck panic=%v", v)
				if !strings.Contains(fmt.Sprint(v), tc.reason) {
					t.Fail()
				}
			}()
			toHandlerProvider(tc.h)
		})
	}
	t.Run("missing_context_at_runtime", func(t *testing.T) {
		RegisterResponseStatusProvider[*bc.APIContext](func(r *http.Request) types.ResponseStatusProvider { return bc.GetAPIContext(r) })
		provider := toHandlerProvider(func(*bc.APIContext) { t.Fatal("should not reach endpoint") })
		t.Log("precheck succeeded")
		defer func() {
			v := recover()
			t.Logf("runtime panic=%v", v)
			if !strings.Contains(fmt.Sprint(v), "APIContexter must run") {
				t.Fail()
			}
		}()
		provider(nil).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/probe", nil))
	})
}
func TestHTTP1(t *testing.T) {
	for _, tc := range []struct {
		mode                         string
		gate, endpoint, after, final int
	}{{"gitea/early_hints", 103, 0, 103, 200}, {"gitea/flush_first", 0, 1, 202, 200}, {"bescom/early_hints", 0, 1, 202, 202}, {"bescom/flush_first", 200, 0, 200, 200}} {
		t.Run(tc.mode, func(t *testing.T) {
			type sample struct{ gate, endpoint, after int }
			done := make(chan sample, 1)
			rt := NewRouter()
			var obs sample
			rt.Get("/probe", func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(tc.mode, "/early_hints") {
					w.WriteHeader(103)
				} else {
					w.(http.Flusher).Flush()
				}
				obs.gate = w.(types.ResponseStatusProvider).WrittenStatus()
			}, func(w http.ResponseWriter, r *http.Request) { obs.endpoint++; w.WriteHeader(202) })
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var c interface {
					http.ResponseWriter
					types.ResponseStatusProvider
				}
				if strings.HasPrefix(tc.mode, "bescom/") {
					c = bc.WrapResponseWriter(w)
				} else {
					c = gc.WrapResponseWriter(w)
				}
				rt.chiRouter.ServeHTTP(c, r)
				obs.after = c.WrittenStatus()
				done <- obs
			}))
			defer srv.Close()
			res, err := srv.Client().Get(srv.URL + "/probe")
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			got := <-done
			t.Logf("gate=%d endpoint=%d trackedAfter=%d clientFinal=%d", got.gate, got.endpoint, got.after, res.StatusCode)
			if got != (sample{tc.gate, tc.endpoint, tc.after}) || res.StatusCode != tc.final {
				t.Fail()
			}
		})
	}
}
```
