package apidocs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
		read(Path)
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
