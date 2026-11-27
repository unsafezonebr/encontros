package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestScan(t *testing.T) {
	mux := http.NewServeMux()
	js := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/javascript")
			fmt.Fprint(w, body)
		}
	}
	mux.HandleFunc("/assets/app.js", js(`import("./chunk.js");//# sourceMappingURL=app.js.map`))
	mux.HandleFunc("/assets/chunk.js", js(`console.log(1)`))
	mux.HandleFunc("/assets/hidden.js", js(`//# sourceMappingURL=hidden.js.map`))
	mux.HandleFunc("/assets/inline.js", js(`//# sourceMappingURL=data:application/json;base64,e30=`))
	mux.HandleFunc("/assets/app.js.map", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"version":3,"sources":["a.js","b.js"],"mappings":""}`)
	})
	// fallback SPA: qualquer outra coisa (incl. hidden.js.map) → 200 + HTML
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><script src="/assets/app.js"></script><script src="/assets/hidden.js"></script><script src="/assets/inline.js"></script></html>`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	var out bytes.Buffer
	if err := scan(srv.URL, &out, true); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{
		fmt.Sprintf("● %s/assets/app.js\n   └─ ✔ %-15s  %s/assets/app.js.map  · 2 sources", srv.URL, "EXPOSED", srv.URL),
		"○ " + srv.URL + "/assets/chunk.js", // descoberto via import("./chunk.js"), sem ref
		fmt.Sprintf("✖ %-15s  %s/assets/hidden.js.map  · SPA fallback?", "not a sourcemap", srv.URL),
		"map embedded in the JS",
		"4 JS · 3 com ref · 2 EXPOSED · 1 não servido",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in output:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\x1b[") {
		t.Errorf("unexpected ANSI codes with useColor=false:\n%s", got)
	}

	out.Reset() // sem -v: JS limpo some, o resumo ainda o conta
	if err := scan(srv.URL, &out, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "chunk.js") || !strings.Contains(out.String(), "4 JS ·") {
		t.Errorf("non-verbose output wrong:\n%s", out.String())
	}
}
