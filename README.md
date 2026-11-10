# Karte Renderer

`KarteRenderer` is the rendering-focused Go module extracted from
[`kirimine170/Karte`](https://github.com/kirimine170/Karte). It provides a
library API and the `karte-renderer` CLI for normal Markdown documents and
Marp slide decks.

## Supported conversions

| Input | HTML | PDF | PPTX |
| --- | --- | --- | --- |
| Markdown | built-in | Chromium, with `wkhtmltopdf` fallback | - |
| Marp Markdown (`marp: true`) | official Marp CLI | official Marp CLI | official Marp CLI |

The split is intentional:

- Normal Markdown uses the CommonMark-compliant
  [goldmark](https://github.com/yuin/goldmark) renderer with GFM tables,
  strikethrough, task lists, autolinks, footnotes, and definition lists.
- Marp output delegates to the
  [official Marp CLI](https://github.com/marp-team/marp-cli), so themes,
  directives, speaker notes, PDF, and PowerPoint output behave like Marp
  rather than a partial reimplementation.
- Normal document PDF output prefers a Chromium-family browser for modern CSS
  support. Existing `wkhtmltopdf` integrations remain supported.

On Windows, automatic PDF engine discovery checks `PATH` first and then the
standard per-machine and per-user installation directories for Microsoft Edge,
Google Chrome, Brave, and Chromium. A separately installed `wkhtmltopdf` is not
required when one of those browsers is available. Set `KARTE_PDF_BINARY` only
when an explicit browser or compatibility binary must be used.

Marp's normal PPTX output prioritizes visual fidelity and stores rendered
slides as images. `--pptx-editable` is experimental, needs LibreOffice as well
as a browser, does not preserve every complex style, and does not support
presenter notes. See the
[Marp CLI documentation](https://github.com/marp-team/marp-cli#convert-to-powerpoint-document-pptx-).

## Features

- CommonMark and GitHub Flavored Markdown rendering.
- Real YAML front matter, including lists, booleans, numbers, and nested data.
- Karte-compatible fields: `title`, `marp`, `theme`, `layout`, `owners`,
  `viewers`, and typed `printout`; all metadata is also available through
  `FrontMatter.Data`.
- Root-scoped Markdown, CSV, and TeX `@import` directives, including nested
  import expansion, cycle detection, selected CSV columns, inline or display
  TeX placeholders, and symlink escape protection.
- Offline KaTeX rendering for `$...$`, `$$$...$$$`, and imported TeX, with the
  JavaScript, CSS, and WOFF2 fonts embedded only when a document contains math.
- Project layouts in `themes/default/preview.html` or
  `themes/default/layout.html`, with a printable standalone fallback layout.
- A built-in Purple Color Palette stylesheet for normal Markdown documents,
  with explicit custom CSS and no-CSS modes.
- A4 portrait, zero physical page-margin defaults plus validated
  A3/A4/A5/B4/B5/Letter/Legal overrides, mirrored book margins, running
  header/footer, page-number folios, and right-page chapter starts for
  normal-document PDF output.
- Local asset resolution when HTML is written to a different output directory.
- Context-aware Go APIs, atomic HTML writes, actionable external-tool errors,
  and a dependency doctor.
- An additive `RenderResult` API for front matter, render dependencies, links,
  assets, and non-fatal diagnostics.
- An additive, context-aware `Previewer` API backed by a reusable official
  Marp Core process, with document kind, page mode, stable per-render page IDs,
  UTF-8/UTF-16 source ranges, cancellation, and root-scoped preview assets.

## Requirements

- Go 1.22 or newer.
- Node.js 18 or newer plus `npm ci` for Marp output.
- Google Chrome, Chromium, Microsoft Edge, or Brave for normal document PDF.
- A Marp-supported browser for Marp PDF/PPTX. Chrome works for both pipelines.
- LibreOffice only when using experimental editable PPTX output.

Install and build:

```sh
npm ci
go build -o bin/karte-renderer ./cmd/karte-renderer
bin/karte-renderer doctor
```

`package-lock.json` pins both Marp CLI and the directly used Marp Core version.
Normal Markdown preview does not require Node.js. Marp preview requires Node.js
but does not start Chromium or another browser.

On Windows, npm's local `node_modules/.bin/marp.cmd` and global `marp.cmd`
launchers are resolved to the official `marp-cli.js` and run with Node.js.
`MARP_BINARY` can also point directly to that JavaScript entry point or a
native Marp executable. Input paths and arguments containing spaces, Japanese
text, `&`, or `%` are passed directly without shell expansion.

Math-enabled HTML remains standalone: the renderer embeds KaTeX and its fonts
directly into the generated document, so previews and PDFs work offline.

## Releases

Go consumers should use a tagged release rather than a pseudo-version:

```sh
go get github.com/kirimine170/KarteRenderer@v0.1.0
```

Tags use Semantic Versioning with a leading `v`. GitHub Releases also provide
prebuilt `karte-renderer` command archives and SHA-256 checksums. The complete
versioning, artifact, changelog, release, and rollback procedure is in
[`RELEASE.md`](RELEASE.md).

## CLI

Instagram画像投稿のJPEG出力・端末別HTMLプレビューは，独立した`instagram`サブコマンドから使えます．Go APIとJSON形式は[Instagramレンダリング](docs/instagram.md)を参照してください．JPEG書き出しはNode.js・ブラウザ・Wailsに依存しません．

```sh
# Normal Markdown
bin/karte-renderer document.md output/document.html
bin/karte-renderer document.md output/document.pdf

# Marp, selected by `marp: true` front matter
bin/karte-renderer slides.md output/slides.html
bin/karte-renderer --allow-local-files slides.md output/slides.pdf
bin/karte-renderer --allow-local-files slides.md output/slides.pptx
```

Common options:

```text
--root PATH             trusted project root for themes and @import
--hardwrap              turn Markdown soft breaks into <br>
--css PATH              replace the built-in document CSS with this file
--no-css                disable CSS for normal Markdown documents
--theme NAME_OR_CSS     override the Marp theme
--theme-set CSS         add Marp theme CSS; repeatable
--allow-local-files     allow trusted local assets in Marp browser exports
--html                  allow trusted raw HTML in Marp (needed for CSV imports)
--browser-path PATH     explicitly choose Marp's browser
--pptx-editable         request Marp's experimental editable PPTX
--pdf-engine ENGINE     auto, chromium, or wkhtmltopdf for document PDF
--pdf-binary PATH       explicitly choose the document PDF executable
--pdf-page-size SIZE    A3, A4, A5, B4, B5, Letter, or Legal
--pdf-orientation MODE  portrait or landscape
--pdf-margin LENGTHS    one to four physical page-margin lengths
--pdf-inside-margin N   binding-edge margin for mirrored pages
--pdf-outside-margin N  outside-edge margin for mirrored pages
--pdf-header TEXT       running page header
--pdf-footer TEXT       running page footer
--pdf-page-numbers      show outside-edge page-number folios (or =false)
--pdf-chapter-start N   right or any
--preflight             validate assets, layout, page size/count, fonts, and TeX
--expected-pages N      require an exact PDF page count and enable preflight
--preflight-report PATH write the machine-readable preflight JSON report here
--pdfinfo-binary PATH   explicitly choose Poppler pdfinfo
--pdffonts-binary PATH  explicitly choose Poppler pdffonts
--pdftotext-binary PATH explicitly choose Poppler pdftotext
```

The environment variables `MARP_BINARY` and `KARTE_PDF_BINARY` are also
supported. The CLI looks for a project-local `node_modules/.bin/marp` before
reporting a missing Marp installation.

## Go API

Render an embedded Markdown document:

```go
html, frontMatter, err := renderer.RenderMarkdown(projectRoot, "content/page.md")
```

Collect the complete render metadata contract when the caller needs dependency
tracking or asset diagnostics:

```go
result, err := renderer.RenderMarkdownResult(projectRoot, "content/page.md")
fmt.Println(result.Metadata.Dependencies)
fmt.Println(result.Metadata.Diagnostics)
```

The versioning, path, ordering, and diagnostic rules are documented in
[`docs/render-result-metadata.md`](docs/render-result-metadata.md).

Create a reusable preview lifecycle when Karte needs normal Markdown or Marp
HTML without file export:

```go
previewer, err := renderer.NewPreviewer()
if err != nil {
    return err
}
defer previewer.Close()

result, err := previewer.Render(ctx, projectRoot, source, renderer.PreviewOptions{
    Path: "slides/talk.marp.md",
})
fmt.Println(result.Kind, result.PageMode, result.Pages)
```

The Node process starts lazily only for Marp and is reused by warm renders.
Raw HTML is disabled unless `TrustedHTML` is explicitly enabled. Preview
themes and local assets must remain inside the project root, and the returned
document blocks scripts and network resource loading. The complete schema,
coordinate system, page-ID guarantees, import behavior, and lifecycle rules
are documented in [`docs/preview-contract.md`](docs/preview-contract.md).

Convert a file based on its metadata and output extension:

```go
frontMatter, err := renderer.ConvertFile(ctx, "slides.md", "build/slides.pptx", renderer.ConvertOptions{
    Root: projectRoot,
    Marp: renderer.MarpOptions{
        AllowLocalFiles: true,
    },
})
```

For a B5 book, Go callers can override the same fields individually:

```go
pageNumbers := true
frontMatter, err := renderer.ConvertFile(ctx, "book.md", "build/book.pdf", renderer.ConvertOptions{
    Root: projectRoot,
    PDF: renderer.PDFOptions{
        PageSize:      "B5",
        Orientation:   "portrait",
        Margin:        "18mm 15mm",
        InsideMargin:  "20mm",
        OutsideMargin: "14mm",
        Header:        "Book title",
        PageNumbers:   &pageNumbers,
        ChapterStart:  "right",
    },
    Preflight: renderer.PreflightOptions{
        Enabled:       true,
        ExpectedPages: 48,
        ReportPath:    "build/book.preflight.json",
    },
})
```

## Book printout front matter

```yaml
printout:
  size: B5
  orientation: portrait
  margin: 18mm 15mm
  insideMargin: 20mm
  outsideMargin: 14mm
  header: Book title
  footer: Chapter title
  pageNumbers: true
  chapterStart: right
  expected_pages: 48
```

`printout: B5` is available as a shorthand. Explicit CLI/Go fields override
only their matching front-matter fields. The renderer emits the settings as a
late paged-media override, so screen styling is unchanged; mirrored `:left`
and `:right` rules put the inside margin on the binding edge.

The built-in stylesheet uses `@page { margin: 0; }`, so selecting only a page
size keeps the physical page full-bleed capable. `margin`, `insideMargin`, and
`outsideMargin` are explicit physical page-box controls and continue to
override that default. Content safe areas are a layout/theme responsibility:
add padding or an equivalent inner content wrapper there when text must stay
away from trim and binding edges without preventing backgrounds or decoration
from reaching the page edge. Custom stylesheets remain responsible for their
own `@page` defaults.

`expected_pages` automatically enables PDF preflight. Preflight runs after the
PDF is written, keeps the PDF on failure, and writes `<output>.preflight.json`
unless `--preflight-report` selects another path. It checks local HTML assets,
visible raw TeX, browser overflow/clipping, page count and B5/A-series size,
font embedding, and extracted PDF text. The CLI exits non-zero if any check
fails. Layout checks require Chrome/Chromium; PDF inspection requires Poppler's
`pdfinfo`, `pdffonts`, and `pdftotext`. `karte-renderer doctor` reports all four
dependencies.

### Page breaks and keep rules

Use a standalone directive for a deterministic page boundary:

```md
@pagebreak
@pagebreak(before)
@pagebreak(after)
```

The plain form is an alias for `before`; directives in fenced code blocks stay
literal. Print CSS also keeps headings with their following block and avoids
splitting figures, captions, images, tables, code blocks, blockquotes, and
display equations when the paged-media engine can honor the constraint.
Trusted HTML/templates may use `.karte-break-before`, `.karte-break-after`,
`.karte-keep-with-next`, or `.karte-keep-together` directly.

### Deterministic CSV charts

`@chart` generates an inline, responsive SVG during rendering. It does not
load JavaScript, fonts, or chart services at runtime:

```md
@chart(type="scatter" path="data/performances.csv" x="attendance" y="profit" series="venue" title="Attendance and profit" xLabel="Attendance" xUnit="people" yLabel="Profit" yUnit="JPY" note="Source: performance log")
```

The initial chart types are `scatter`, `line`, `bar`, and `histogram`.
`width`/`height` set the SVG view box and `bins` controls a histogram. A
`series` column produces a stable legend with monochrome-safe marker shapes and
dash patterns. CSV paths use the same project-root and symlink safety boundary
as imports, and invalid or missing numeric values fail the conversion with a
row/column error.

### Figures, tables, and cross references

Use stable IDs for image figures, annotated Markdown tables, and charts:

```md
See @ref(overview), @ref(results), and @ref(profit).

@figure(id="overview" src="assets/overview.svg" alt="Overview" caption="System overview" source="Internal model")

@table(id="results" caption="Estimated results" source="Performance log")
| Item | Value |
| --- | ---: |
| A | 10 |

@chart(type="scatter" path="data.csv" x="x" y="y" id="profit" caption="Profit curve" source="Performance log")
```

Figures and tables have independent document-order numbering. Forward
references are supported; unknown and duplicate IDs fail the render. Captions,
optional `source`/`note` lines, and their figure/table are wrapped in one
semantic `<figure>` so the pagination layer can keep the unit together.
References written inside inline or fenced code stay literal.

The lower-level `ExportMarp` and `ExportHTMLPDF` functions are available when
the caller already owns the Markdown/HTML pipeline. The legacy
`ExportPDFWithBinary` function remains a direct `wkhtmltopdf` compatibility
API.

## Project layouts and imports

`RenderMarkdown` searches in this order:

1. `themes/default/preview.html`
2. `themes/default/layout.html`
3. the built-in standalone layout

Layouts may contain `{{TITLE}}`, `{{CSS}}`, `{{KATEX}}`, and `{{CONTENT}}`
placeholders.
`{{CSS}}` is replaced by a complete `<style>` element. It contains the bundled
`assets/default.css` by default, the file supplied with `--css PATH` when set,
or nothing when `--no-css` is set. Relative `--css` paths are resolved from the
current working directory. These options affect normal Markdown documents;
Marp continues to use its own theme options.
`{{KATEX}}` is populated only when math is present. Layouts without that
placeholder receive the runtime automatically before `</head>`.

The versioned Karte Format package contract groups a Markdown layout and
ordered stylesheets, Marp themes, and shared assets under one local directory.
See [the v0.1 specification](docs/karte-format-v0.1.md), its
[JSON Schema](docs/karte-format-v0.1.schema.json), and the
[minimal package template](examples/karte-format-v0.1). The Go API exposes
`ParseFormatManifest` and `LoadFormatManifest` for strict manifest validation;
package application through conversion options is tracked separately.

The [activity report fixture](examples/karte-format-report) is a complete
package with normal Markdown and Marp inputs, a shared progress graphic,
matching document/slide tokens, and machine-readable output expectations. It
exercises `ResolveFormatPackageAssets` as a realistic distribution example.

```md
@import(type="md" path="partials/intro.md")
@import(type="csv" path="data/results.csv" select="Name,Score")
@import(type="tex" path="math/model.tex" display="block")
```

Paths are resolved relative to the current Markdown file and must stay below
the configured project root. TeX imports default to display mode and also
accept `display="inline"`. Marp CSV and TeX imports produce HTML, so pass
`--html` only for trusted input.

A minimal multi-file example is available in `examples/karte-format-basic`.
The more involved fixture in `testdata/karte-format/complex` combines nested
Markdown imports, CSV projections, TeX modes, and a WebP asset.

## Security notes

- `RenderMarkdown` preserves raw HTML for compatibility with Karte templates;
  treat rendered Markdown as trusted or sanitize the resulting HTML before
  serving untrusted user content.
- Marp blocks local file access by default. `--allow-local-files` deliberately
  follows Marp's security model and should only be used for trusted decks.
- `@import` rejects lexical path traversal, symlink escapes, cycles, and import
  nesting deeper than 32 levels.

## Development

```sh
go test ./...
go vet ./...
npm test

# End-to-end samples
go run ./cmd/karte-renderer examples/document.md output/document.pdf
go run ./cmd/karte-renderer examples/slides.md output/slides.pptx
```

The test suite covers GFM, structured YAML, math/code boundaries, layouts,
imports, path safety, book printout precedence and validation, PDF preflight,
Marp invocation, PDF-engine invocation, and CLI behavior. The Node tests validate the linked
karte-format fixture resources and render every fixture formula with the pinned
KaTeX release.
