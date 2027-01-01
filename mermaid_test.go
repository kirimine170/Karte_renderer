package renderer

import (
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const mermaidDiagram = "```mermaid\nflowchart LR\n  A[Start] --> B[Finish]\n```"

func TestMermaidRuntimeAndMultipleDiagrams(t *testing.T) {
	rendered, _, err := RenderString(t.TempDir(), mermaidDiagram+"\n\n"+"```mermaid\nsequenceDiagram\n  Alice->>Bob: Hello\n```")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<style id="karte-mermaid-css">`,
		`<script id="karte-mermaid-library" data-mermaid-version="13.0.0">`,
		`<script id="karte-mermaid-bootstrap">`,
		`mermaid.initialize({`,
		`startOnLoad: false`,
		`securityLevel: "strict"`,
		`htmlLabels: false`,
		`document.documentElement.dataset.theme === "dark"`,
		`document.body.dataset.theme === "dark"`,
		`window.matchMedia("(prefers-color-scheme: dark)").matches`,
		`theme: dark ? "dark" : "default"`,
		`mermaid.render(id, source)`,
		`setAttribute("data-mermaid-rendered", "true")`,
		`message.textContent =`,
		`fallback.textContent = source`,
		`data-mermaid="flowchart LR` + "\n  A[Start] --&gt; B[Finish]\n",
		`data-mermaid="sequenceDiagram` + "\n  Alice-&gt;&gt;Bob: Hello\n",
	} {
		assertContains(t, rendered, want)
	}
	if strings.Count(rendered, `<div class="karte-mermaid" data-mermaid=`) != 2 ||
		strings.Count(rendered, `id="karte-mermaid-library"`) != 1 {
		t.Fatal("expected two placeholders and one copy of the library")
	}
}

func TestMermaidLeavesOtherMarkdownBlocksAlone(t *testing.T) {
	source := strings.Join([]string{
		"# No diagrams\n\nUse `data-mermaid=\"example\"` in HTML.",
		"````markdown\n" + mermaidDiagram + "\n````",
		"~~~mermaid\nflowchart LR\n~~~",
		"> " + strings.ReplaceAll(mermaidDiagram, "\n", "\n> "),
		"- item\n\n  " + strings.ReplaceAll(mermaidDiagram, "\n", "\n  "),
		"<!--\n" + mermaidDiagram + `
<div data-mermaid="comment">Hidden</div>
-->`,
	}, "\n\n")
	rendered, _, err := RenderString(t.TempDir(), source)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, rendered, `<pre><code class="language-markdown">`)
	if strings.Count(rendered, `<pre><code class="language-mermaid">`) != 3 {
		t.Fatal("tilde, quoted, and list fences should still be code blocks")
	}
	if strings.Contains(rendered, `id="karte-mermaid-`) || strings.Contains(rendered, `class="karte-mermaid"`) || strings.Contains(rendered, "{{MERMAID}}") {
		t.Fatal("the document contains no Mermaid diagrams")
	}
}

func TestMermaidEscapesSourceAndKeepsMathLiteral(t *testing.T) {
	source := "flowchart LR\n  A[\"</ScRiPt><img src='missing.png'>& $$a$$ $$$b$$$ $c$\"]\n"
	rendered, _, err := RenderString(t.TempDir(), "```mermaid\n"+source+"```")
	if err != nil {
		t.Fatal(err)
	}
	escaped := html.EscapeString(source)
	assertContains(t, rendered, `<div class="karte-mermaid" data-mermaid="`+escaped+`"><pre>`+escaped+`</pre></div>`)
	if strings.Contains(rendered, `data-katex=`) || strings.Contains(rendered, source) {
		t.Fatal("diagram source was reinterpreted as HTML or math")
	}
}

func TestMermaidRuntimePlacement(t *testing.T) {
	for _, test := range []struct {
		name, head, afterRuntime string
	}{
		{"placeholder", `{{MERMAID}}<meta name="after-mermaid">`, `<meta name="after-mermaid">`},
		{"fallback", `<meta name="before-mermaid">`, `</HEAD>`},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			theme := filepath.Join(root, "themes", "default")
			if err := os.MkdirAll(theme, 0o755); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(theme, "preview.html"), "<html><HEAD>"+test.head+"</HEAD><body>{{CONTENT}}</body></html>")
			rendered, _, err := RenderString(root, mermaidDiagram)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(rendered, `</script>`+test.afterRuntime) {
				t.Fatalf("expected the Mermaid bootstrap before %q", test.afterRuntime)
			}
			if strings.Count(rendered, `id="karte-mermaid-library"`) != 1 || strings.Contains(rendered, "{{MERMAID}}") {
				t.Fatal("expected exactly one Mermaid runtime in the layout")
			}
		})
	}
}

func TestMermaidScriptClosingTags(t *testing.T) {
	const sample = `const a = "</SCRIPT>"; const b = '</sCrIpT >';`
	const want = `const a = "<\/SCRIPT>"; const b = '<\/sCrIpT >';`
	if got := escapeMermaidScript(sample); got != want {
		t.Fatalf("escaped script = %q, want %q", got, want)
	}
	const opener = `<script id="karte-mermaid-library" data-mermaid-version="` + mermaidVersion + `">`
	_, script, found := strings.Cut(embeddedMermaidRuntime, opener)
	script, closed := strings.CutSuffix(script, `</script><script id="karte-mermaid-bootstrap">`+mermaidBootstrap+`</script>`)
	if !found || !closed || !strings.Contains(script, mermaidLicense) || scriptCloseRe.MatchString(script) {
		t.Fatal("the embedded library and license must fit in one inline script")
	}
}
