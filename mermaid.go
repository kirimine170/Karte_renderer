package renderer

import (
	"bytes"
	_ "embed"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
)

const mermaidVersion = "13.0.0"

//go:embed assets/mermaid/mermaid.min.js
var mermaidLibrary string

//go:embed assets/mermaid/LICENSE
var mermaidLicense string

var scriptCloseRe = regexp.MustCompile(`(?i)</script`)
var mermaidAttributeRe = regexp.MustCompile(`(?i)<[a-z][\w:-]*(?:[^<>"']|"[^"]*"|'[^']*')*?\sdata-mermaid=`)

var embeddedMermaidRuntime = `<style id="karte-mermaid-css">` + mermaidStyle + `</style>` +
	`<script id="karte-mermaid-library" data-mermaid-version="` + mermaidVersion + `">` +
	escapeMermaidScript("/*!\n"+strings.ReplaceAll(mermaidLicense, "*/", "* /")+"\n*/\n"+mermaidLibrary) + `</script>` +
	`<script id="karte-mermaid-bootstrap">` + mermaidBootstrap + `</script>`

const mermaidStyle = `
.karte-mermaid { margin: 1.2em 0; }
.karte-mermaid > svg { display: block; max-width: 100%; height: auto; margin: 0 auto; }
.karte-mermaid > pre { white-space: pre-wrap; overflow-wrap: anywhere; }
@media print { .karte-mermaid { break-inside: avoid; } }
`

const mermaidBootstrap = `(function () {
  async function renderDiagrams() {
    const dark = document.documentElement.dataset.theme === "dark" ||
      (document.body && document.body.dataset.theme === "dark") ||
      (window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches);
    mermaid.initialize({
      startOnLoad: false,
      securityLevel: "strict",
      htmlLabels: false,
      theme: dark ? "dark" : "default",
      secure: ["htmlLabels"],
      suppressErrorRendering: true
    });

    let sequence = 0;
    for (const element of document.querySelectorAll("[data-mermaid]:not([data-mermaid-rendered])")) {
      const source = element.getAttribute("data-mermaid");
      let id;
      do {
        id = "karte-mermaid-" + (++sequence);
      } while (document.getElementById(id));
      try {
        const { svg } = await mermaid.render(id, source);
        const diagram = new DOMParser().parseFromString(svg, "image/svg+xml").documentElement;
        if (diagram.localName !== "svg" || diagram.namespaceURI !== "http://www.w3.org/2000/svg") {
          throw new Error("Mermaid did not return a valid SVG");
        }
        element.replaceChildren(document.importNode(diagram, true));
        element.setAttribute("data-mermaid-rendered", "true");
      } catch (error) {
        const message = document.createElement("p");
        message.textContent = "Mermaid: " + (error.message || String(error));
        const fallback = document.createElement("pre");
        fallback.textContent = source;
        element.replaceChildren(message, fallback);
      }
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", renderDiagrams, { once: true });
  } else {
    renderDiagrams();
  }
})();`

func escapeMermaidScript(script string) string {
	return scriptCloseRe.ReplaceAllStringFunc(script, func(closing string) string {
		return `<\/` + closing[2:]
	})
}

func mermaidRuntimeFor(content string) string {
	if !strings.Contains(content, "data-mermaid=") || !mermaidAttributeRe.MatchString(katexProtectedHTMLRe.ReplaceAllString(content, "")) {
		return ""
	}
	return embeddedMermaidRuntime
}

// protectMermaidFences uses Goldmark's top-level blocks so fences inside code,
// lists, block quotes, or comments stay intact. Restore the diagrams after math.
func protectMermaidFences(document ast.Node, source []byte) *strings.Replacer {
	prefix := "KARTE_MERMAID"
	for bytes.Contains(source, []byte(prefix)) {
		prefix += "_"
	}
	var replacements []string
	for node := document.FirstChild(); node != nil; {
		next := node.NextSibling()
		if block, ok := node.(*ast.FencedCodeBlock); ok && isMermaidFence(block, source) {
			var diagram strings.Builder
			for i := 0; i < block.Lines().Len(); i++ {
				line := block.Lines().At(i)
				diagram.Write(line.Value(source))
			}
			escaped := html.EscapeString(diagram.String())
			marker := fmt.Sprintf("<!--%s_%d-->", prefix, len(replacements)/2)
			placeholder := ast.NewString([]byte(marker + "\n"))
			placeholder.SetCode(true)
			document.ReplaceChild(document, node, placeholder)
			replacements = append(replacements, marker, `<div class="karte-mermaid" data-mermaid="`+escaped+`"><pre>`+escaped+`</pre></div>`)
		}
		node = next
	}
	return strings.NewReplacer(replacements...)
}

func isMermaidFence(block *ast.FencedCodeBlock, source []byte) bool {
	if string(block.Language(source)) != "mermaid" {
		return false
	}
	// Goldmark uses the same node type for backtick and tilde fences.
	opener := bytes.TrimRight(source[:block.Info.Segment.Start], " \t")
	return bytes.HasSuffix(opener, []byte("```"))
}
