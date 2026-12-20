package routing

import (
	"strings"
	"sync"
	"testing"
)

func TestFuncInfoLabels(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{"", "fallback"}, {"handler.go", "handler.go"}, {"web/handler.go", "web/handler.go"},
		{"github.com/example/app/web/handler.go", "web/handler.go"},
	} {
		if got := shortenFilename(tc.path, "fallback"); got != tc.want {
			t.Errorf("%q: %q", tc.path, got)
		}
	}
	for _, tc := range []struct{ name, want string }{
		{"serve.func1", "serve"}, {"serve.func42.func2", "serve.func42"}, {"serve.func", "serve.func"},
		{"serve.func1a", "serve.func1a"}, {"serve-fm", "serve-fm"},
	} {
		if got := trimAnonymousFunctionSuffix(tc.name); got != tc.want {
			t.Errorf("%q: %q", tc.name, got)
		}
	}
	var missing func()
	for _, v := range []any{nil, missing, "invalid"} {
		if got := GetFuncInfo(v); got != nil || got.String() != "unknown-handler" {
			t.Errorf("bad fallback %v", got)
		}
	}
}

func TestFuncInfoCache(t *testing.T) {
	const label = "settings"
	var entries [32]*FuncInfo
	var wg sync.WaitGroup
	for i := range entries {
		wg.Go(func() { entries[i] = GetFuncInfo(TestFuncInfoCache, label) })
	}
	wg.Wait()
	for _, entry := range entries {
		if entry == nil || entry != entries[0] || entry.shortName != label {
			t.Fatalf("inconsistent alias: %v", entry)
		}
	}
	base := GetFuncInfo(TestFuncInfoCache)
	other := GetFuncInfo(TestFuncInfoLabels, label)
	if base == entries[0] || !strings.HasSuffix(base.shortName, ".TestFuncInfoCache") || base != GetFuncInfo(TestFuncInfoCache) {
		t.Fatal("alias changed original", base)
	}
	if other == entries[0] || other.name == base.name || other.line == base.line || other.shortName != label {
		t.Fatal("alias reused the wrong declaration", other)
	}
}
