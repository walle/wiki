package wiki_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/walle/wiki"
)

func Test_NewRequestLanguageInterpolation(t *testing.T) {
	r, err := wiki.NewRequest("example.com", "Test", "sv")
	if err != nil {
		t.Errorf("Could not create request: %s\n", err)
	}

	expected := "example.com?action=query&converttitles=&exintro=&explaintext=" +
		"&format=json&inprop=url&prop=extracts%7Cinfo&redirects=&titles=Test"
	if r.String() != expected {
		t.Errorf("Expected %s got %s", expected, r.String())
	}

	r, err = wiki.NewRequest("%s.example.com", "Test", "sv")
	if err != nil {
		t.Errorf("Could not create request: %s\n", err)
	}

	expected = "sv.example.com?action=query&converttitles=&exintro=" +
		"&explaintext=&format=json&inprop=url&prop=extracts%7Cinfo" +
		"&redirects=&titles=Test"
	if r.String() != expected {
		t.Errorf("Expected %s got %s", expected, r.String())
	}
}

func TestExecuteEmptyIntroduction(t *testing.T) {
	for _, tt := range []struct {
		name, page, want string
		requests         int32
	}{
		{"no introduction", `{"pageid":224516,"extract":""}`, "Definition", 2},
		{"intro present", `{"pageid":224516,"extract":"Intro"}`, "Intro", 1},
		{"missing page", `{"missing":""}`, "", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var requests int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&requests, 1)
				if !strings.Contains(r.UserAgent(), "github.com/walle/wiki") {
					t.Errorf("missing wiki user agent: %q", r.UserAgent())
				}
				q := r.URL.Query()
				page := tt.page
				if _, intro := q["exintro"]; !intro {
					if q.Get("exchars") == "" || q.Get("titles") != "potluck" {
						t.Errorf("unexpected fallback query: %v", q)
					}
					page = `{"pageid":224516,"extract":"Definition"}`
				}
				fmt.Fprintf(w, `{"query":{"pages":{"1":%s}}}`, page)
			}))
			defer server.Close()
			req, err := wiki.NewRequest(server.URL, "potluck", "en")
			if err != nil {
				t.Fatal(err)
			}
			original := req.String()
			resp, err := req.Execute(false)
			if err != nil {
				t.Fatal(err)
			}
			page, err := resp.Page()
			if err != nil {
				t.Fatal(err)
			}
			count := atomic.LoadInt32(&requests)
			if page.Content != tt.want || count != tt.requests || req.String() != original {
				t.Errorf("got %q in %d requests, URL %s", page.Content, count, req)
			}
		})
	}
}
