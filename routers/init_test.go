package routers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestNormalRoutes(t *testing.T) {
	router := NormalRoutes("test", nil)
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/", 200},
		{"POST", "/", 405},
		{"GET", "/unknown", 404},
		{"POST", "/api/v1/version", 405},
		{"GET", "/api/v1/unknown", 404},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			switch tc.status {
			case http.StatusOK:
				if got := rec.Body.String(); got != "Welcome to BESCOM\n" {
					t.Errorf("body = %q", got)
				}
			case http.StatusMethodNotAllowed:
				// Allow may be split over multiple headers and the order is immaterial.
				methods := strings.Fields(strings.ReplaceAll(strings.Join(rec.Header().Values("Allow"), ","), ",", " "))
				slices.Sort(methods)
				if !slices.Equal(methods, []string{"GET", "HEAD"}) {
					t.Errorf("Allow = %v, want GET and HEAD", methods)
				}
			}
		})
	}
}

func TestHead(t *testing.T) {
	// Use a real HTTP server because ResponseRecorder retains handler writes for HEAD.
	server := httptest.NewServer(NormalRoutes("test", nil))
	defer server.Close()
	for _, path := range []string{"/", "/api/v1/version"} {
		resp, err := server.Client().Head(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK || len(body) != 0 {
			t.Errorf("HEAD %s: status = %d, body = %q", path, resp.StatusCode, body)
		}
	}
}

func TestVersion(t *testing.T) {
	router := NormalRoutes("1.2.3", nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/version", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"version":"1.2.3"}` {
		t.Errorf("body = %q", got)
	}
}
