// jsmapscan -t <url>: extrai os .js de um alvo HTTP e procura referências a source maps (.js.map).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	client = &http.Client{Timeout: 15 * time.Second}
	// <script src>, <link rel=modulepreload href> apontando para .js/.mjs
	scriptRe = regexp.MustCompile(`(?i)(?:src|href)\s*=\s*["']([^"']+?\.m?js(?:\?[^"']*)?)["']`)
	// strings que parecem path de chunk dentro de um JS: "./chunk-abc.js"
	jsRe = regexp.MustCompile("[\"'`]([\\w@~./-]+\\.m?js)[\"'`]")
	// grupo 1: //# sourceMappingURL=X; grupo 2: qualquer outra menção a "*.js.map"
	mapRe = regexp.MustCompile("//[#@]\\s*sourceMappingURL=(\\S+)|([^\\s\"'`()<>]+\\.m?js\\.map)")
)

type resp struct {
	url    *url.URL // URL final, pós-redirect
	status int
	header http.Header
	body   []byte
}

func get(u string) (*resp, error) {
	r, err := client.Get(u)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, 32<<20)) // alvo é input não confiável
	return &resp{r.Request.URL, r.StatusCode, r.Header, b}, err
}

// resolve devolve a URL absoluta de cada match (grupo 1) de re em body, relativa a base.
func resolve(base *url.URL, re *regexp.Regexp, body []byte) []string {
	var out []string
	for _, m := range re.FindAllSubmatch(body, -1) {
		if u, err := base.Parse(string(m[1])); err == nil {
			u.Fragment = ""
			out = append(out, u.String())
		}
	}
	return out
}

// useColor é ligado só no main (stdout é TTY e NO_COLOR vazio); testes rodam sem cor.
// ponytail: ANSI cru, sem Windows legado; trocar por lib se precisar.
var useColor bool

const red, yellow, cyan, dim, bold = "1;31", "33", "36", "2", "1"

func paint(code, s string) string {
	if !useColor {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

const version = "0.1.0"

var logo = [3]string{
	"   ╦╔═╗╔╦╗╔═╗╔═╗╔═╗╔═╗╔═╗╔╗╔",
	"   ║╚═╗║║║╠═╣╠═╝╚═╗║  ╠═╣║║║",
	"  ╚═╝╚═╝╩ ╩╩ ╩╩  ╚═╝╚═╝╩ ╩╝╚╝",
}

// banner: logo + painel de contexto da execução. Vai para stderr (ver main).
func banner(w io.Writer, target string, verbose bool) {
	mode := "off"
	if verbose {
		mode = "on"
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, paint("1;36", logo[0]))
	fmt.Fprintln(w, paint("1;36", logo[1]))
	fmt.Fprintf(w, "%s  %s\n", paint("1;36", logo[2]), paint(dim, "v"+version))
	fmt.Fprintf(w, "  %s\n\n", paint(dim, "source map exposure scanner"))
	for _, kv := range [][2]string{
		{"target", paint(cyan, target)},
		{"started", time.Now().Format("2006-01-02 15:04:05")},
		{"verbose", mode},
	} {
		fmt.Fprintf(w, "  %s  %s\n", paint(dim, fmt.Sprintf("%-7s", kv[0])), kv[1])
	}
	fmt.Fprintln(w)
}

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

type mapRes struct {
	url, label, detail string
	exposed            bool
}

// mapStatus consulta o .map e devolve (exposto?, rótulo, detalhe).
func mapStatus(ref string) (bool, string, string) {
	m, err := get(ref)
	if err != nil {
		return false, "unreachable", err.Error()
	}
	if m.status != 200 {
		return false, fmt.Sprintf("HTTP %d", m.status), ""
	}
	var sm struct {
		Version int      `json:"version"`
		Sources []string `json:"sources"`
	}
	if json.Unmarshal(m.body, &sm) != nil || sm.Version != 3 {
		return false, "not a sourcemap", "SPA fallback?"
	}
	return true, "EXPOSED", fmt.Sprintf("%d sources", len(sm.Sources))
}

// ponytail: sequencial, sem cap de nº de JS; worker pool/limite se o alvo for grande.
func scan(target string, out io.Writer, verbose bool) error {
	page, err := get(target)
	if err != nil {
		return err
	}
	queue := resolve(page.url, scriptRe, page.body)
	seen := map[string]bool{}
	var total, withRefs, exposed int // exposed/withRefs contam JS, não refs

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		if seen[u] {
			continue
		}
		seen[u] = true
		js, err := get(u)
		// SPAs (try_files → index.html) respondem 200 + HTML para arquivo inexistente.
		if err != nil || js.status != 200 || strings.Contains(js.header.Get("Content-Type"), "text/html") {
			continue
		}
		total++

		refs := map[string]bool{}
		for _, m := range mapRe.FindAllSubmatch(js.body, -1) {
			refs[string(m[1])+string(m[2])] = true // um dos dois grupos é vazio
		}
		for _, h := range []string{"SourceMap", "X-SourceMap"} {
			if v := js.header.Get(h); v != "" {
				refs[v] = true
			}
		}

		var res []mapRes
		hasExposed := false
		for _, ref := range slices.Sorted(maps.Keys(refs)) {
			if strings.HasPrefix(ref, "data:") { // mapa embutido no próprio JS: já está exposto
				res = append(res, mapRes{"data: URI", "INLINE", "map embedded in the JS", true})
				hasExposed = true
				continue
			}
			abs, err := js.url.Parse(ref)
			if err != nil {
				continue
			}
			abs.Fragment = ""
			ok, label, detail := mapStatus(abs.String())
			res = append(res, mapRes{abs.String(), label, detail, ok})
			hasExposed = hasExposed || ok
		}

		bullet := paint(dim, "○")
		if len(res) > 0 {
			withRefs++
			bullet = paint(yellow, "●")
			if hasExposed {
				exposed++
				bullet = paint(red, "●")
			}
		}
		if len(res) > 0 || verbose { // JS limpo só com -v
			fmt.Fprintf(out, " %s %s\n", bullet, paint(cyan, u))
			for i, r := range res {
				branch, icon, col := "├─", "✖", yellow
				if i == len(res)-1 {
					branch = "└─"
				}
				if r.exposed {
					icon, col = "✔", red
				}
				line := fmt.Sprintf("   %s %s %s  %s", paint(dim, branch), paint(col, icon), paint(col, fmt.Sprintf("%-15s", r.label)), paint(cyan, r.url))
				if r.detail != "" {
					line += paint(dim, "  · "+r.detail)
				}
				fmt.Fprintln(out, line)
			}
			fmt.Fprintln(out)
		}

		// Chunks citados dentro do JS (import("./chunk-x.js")): só no mesmo host.
		// ponytail: nomes montados em runtime (webpack) não são resolvidos.
		for _, c := range resolve(js.url, jsRe, js.body) {
			if cu, err := url.Parse(c); err == nil && cu.Host == js.url.Host {
				queue = append(queue, c)
			}
		}
	}
	exp := fmt.Sprintf("%d EXPOSED", exposed)
	if exposed > 0 {
		exp = paint(red, exp)
	}
	fmt.Fprintln(out, " "+paint(dim, strings.Repeat("─", 40)))
	fmt.Fprintf(out, " %d JS · %d com ref · %s · %d não servido\n\n", total, withRefs, exp, withRefs-exposed)
	return nil
}

func main() {
	t := flag.String("t", "", "target URL (e.g. http://localhost:8080)")
	v := flag.Bool("v", false, "also list JS files with no source map reference")
	q := flag.Bool("q", false, "hide the banner")
	flag.Parse()
	useColor = os.Getenv("NO_COLOR") == "" && isTTY(os.Stdout)
	if *t == "" {
		flag.Usage()
		os.Exit(2)
	}
	if !strings.Contains(*t, "://") {
		*t = "http://" + *t
	}
	// Banner em stderr e só em terminal: pipe/arquivo/CI recebem apenas os resultados.
	if !*q && isTTY(os.Stderr) {
		banner(os.Stderr, *t, *v)
	}
	if err := scan(*t, os.Stdout, *v); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
