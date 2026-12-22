package apidocs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPage(t *testing.T) {
	for _, api := range []string{Cedana, Cloud} {
		mux := http.NewServeMux()
		Register(mux, api)
		s := httptest.NewServer(mux)
		defer s.Close()
		read := func(path string) *http.Response {
			t.Helper()
			r, err := http.Get(s.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			if r.StatusCode != http.StatusOK {
				t.Fatalf("%s: %s", path, r.Status)
			}
			return r
		}
		// The old address still opens the page
		if r := read("/v1/scalar"); r.Request.URL.Path != Path {
			t.Errorf("/v1/scalar went to %s", r.Request.URL.Path)
		}
		for _, file := range []string{"docs.css", "docs.js", "scalar.js"} {
			read(Path + "/" + file)
		}
		var doc struct {
			Paths map[string]map[string]struct{ Summary string }
		}
		if err := json.NewDecoder(read(Path + "/openapi.json").Body).Decode(&doc); err != nil {
			t.Fatal(err)
		}
		if len(doc.Paths) == 0 {
			t.Error("no calls described")
		}
		for path, ops := range doc.Paths {
			if strings.HasPrefix(path, "/v1/staff") {
				t.Errorf("%s is for staff", path)
			}
			for method, op := range ops {
				if op.Summary == "" {
					t.Errorf("%s %s has no title", method, path)
				}
			}
		}
	}
}

// Behind the UI's proxy Cedana Cloud's API is under /cloud: the redirect must stay there.
func TestRedirectIsRelative(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux, Cloud)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/scalar", nil))
	to, err := (&url.URL{Path: "/cloud/v1/scalar"}).Parse(w.Header().Get("Location"))
	if err != nil || to.Path != "/cloud/v1/docs" {
		t.Errorf("redirects to %v (%v)", to, err)
	}
}
