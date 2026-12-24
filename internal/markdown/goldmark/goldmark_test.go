package goldmark

import (
	"strings"
	"testing"
)

func render(source string) string {
	return Parse([]byte(source), nil).Body
}

func TestHeadingsAndMetadata(t *testing.T) {
	document := Parse([]byte("# 中文文档\n\n## 快速开始\n\n## 快速开始\n\nFirst **paragraph** with `code`.\n"), nil)

	if len(document.Headings) != 3 {
		t.Fatalf("expected 3 headings, got %d", len(document.Headings))
	}
	expected := []string{"中文文档", "快速开始", "快速开始-1"}
	for index, id := range expected {
		if document.Headings[index].ID != id {
			t.Errorf("heading %d id = %q, want %q", index, document.Headings[index].ID, id)
		}
	}
	if document.FirstH1 != "中文文档" {
		t.Errorf("first H1 = %q", document.FirstH1)
	}
	if document.FirstParagraph != "First paragraph with code." {
		t.Errorf("first paragraph = %q", document.FirstParagraph)
	}

	multiline := Parse([]byte("first line\nsecond line\n"), nil)
	if multiline.FirstParagraph != "first line second line" {
		t.Errorf("multiline paragraph = %q", multiline.FirstParagraph)
	}

	escaped := Parse([]byte("# A \\*B\\* &amp; C\n"), nil)
	if escaped.FirstH1 != "A *B* & C" || escaped.Headings[0].ID != "a-b-c" {
		t.Errorf("escaped heading = %q / %q", escaped.FirstH1, escaped.Headings[0].ID)
	}
}

func TestHeadingsRenderID(t *testing.T) {
	html := render("## Details\n")
	if !strings.Contains(html, `<h2 id="details">Details</h2>`) {
		t.Fatalf("unexpected heading: %s", html)
	}
}

func TestHardWraps(t *testing.T) {
	for _, source := range []string{"one\ntwo\n", "one  \ntwo\n", "one\\\ntwo\n"} {
		html := render(source)
		if !strings.Contains(html, "<p>one<br>\ntwo</p>") {
			t.Errorf("%q: missing br: %s", source, html)
		}
	}
}

func TestLinksAndImages(t *testing.T) {
	html := Parse([]byte("[next](./next.md) ![pic](./pic.png)\n"), func(destination string, image bool) string {
		return "/resolved" + destination
	}).Body

	for _, want := range []string{
		`<a href="/resolved./next.md">next</a>`,
		`<img src="/resolved./pic.png" alt="pic">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
}

func TestUnsafeLinks(t *testing.T) {
	html := render("[bad](javascript:alert(1)) ![bad](javascript:alert(1)) <javascript:alert(1)>\n")
	if strings.Contains(html, `href="javascript:`) || strings.Contains(html, `src="javascript:`) {
		t.Fatalf("unsafe destination survived: %s", html)
	}
	if !strings.Contains(html, `href="#"`) || !strings.Contains(html, `src=""`) {
		t.Fatalf("unsafe destinations were not neutralised: %s", html)
	}
}

func TestCodeBlocks(t *testing.T) {
	html := render("```go\nfmt.Println(1)\n```\n\n    indented\n")
	for _, want := range []string{
		`<pre><code class="language-go">fmt.Println(1)`,
		"<pre><code>indented\n</code></pre>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
}

func TestContainers(t *testing.T) {
	html := render("::: tip\nhello\n:::\n")
	for _, want := range []string{`<div class="custom-block tip">`, `<p class="custom-block-title">TIP</p>`, "<p>hello</p>"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}

	custom := render("::: warning Watch out\nbody\n:::\n")
	if !strings.Contains(custom, `<p class="custom-block-title">Watch out</p>`) {
		t.Errorf("custom title missing: %s", custom)
	}

	nested := render("::: tip\n::: warning\ninner\n:::\n:::\n")
	if strings.Count(nested, `<div class="custom-block tip">`) != 1 || strings.Count(nested, `<div class="custom-block warning">`) != 1 {
		t.Errorf("nested containers wrong: %s", nested)
	}

	code := render("::: tip\n```text\n:::\n```\n:::\n")
	if !strings.Contains(code, ":::\n</code>") {
		t.Errorf("container marker inside fence was parsed: %s", code)
	}

	details := render("::: details\nhidden\n:::\n")
	if !strings.Contains(details, `<details class="custom-block details">`) || !strings.Contains(details, "<summary") {
		t.Errorf("details container missing: %s", details)
	}

	unknown := render("::: custom\nbody\n:::\n")
	if strings.Contains(unknown, "custom-block") {
		t.Errorf("unknown container name should be text: %s", unknown)
	}

	unclosed := render("::: tip\n")
	if !strings.Contains(unclosed, `<div class="custom-block tip">`) || strings.Count(unclosed, "</div>") != 1 {
		t.Errorf("unclosed container wrong: %s", unclosed)
	}
}

func TestContainerBoundaries(t *testing.T) {
	html := render("::: tip\n- ```\n  :::\n  ```\n:::\n")
	if !strings.Contains(html, ":::\n</code>") || strings.Count(html, "custom-block tip") != 1 {
		t.Fatalf("list fenced block was closed early: %s", html)
	}

	indented := render("::: outer\n- ::: inner\n  x\n  :::\n:::\n")
	if !strings.Contains(indented, "::: inner<br>\nx<br>\n:::") || strings.Count(indented, "custom-block") != 0 {
		t.Fatalf("indented container marker leaked out of list content: %s", indented)
	}

	nested := render("::: warning\n- ::: tip\n  x\n  :::\n:::\n")
	if strings.Count(nested, "custom-block warning") != 1 ||
		strings.Count(nested, "custom-block tip") != 1 ||
		!strings.Contains(nested, `<li>`) {
		t.Fatalf("container did not nest inside a list item: %s", nested)
	}
}

func TestContainerFollowedByContent(t *testing.T) {
	html := render("::: tip\nhello\n:::\nafter\n\n::: tip\n- a\n- b\n:::\nend\n")
	if !strings.Contains(html, `<div class="custom-block tip">`) || !strings.Contains(html, "<p>after</p>") {
		t.Fatalf("container did not end at block boundary: %s", html)
	}
	if !strings.Contains(html, "<li>a</li>") || !strings.Contains(html, "<p>end</p>") {
		t.Fatalf("container with list failed: %s", html)
	}
}

func TestContainerHeadingMetadata(t *testing.T) {
	document := Parse([]byte("# Title\n\n::: tip\n## Inside\n:::\n"), nil)
	if len(document.Headings) != 2 || document.Headings[1].ID != "inside" {
		t.Fatalf("headings = %#v", document.Headings)
	}
}

func TestContainerInsideBlockquote(t *testing.T) {
	html := render("> ::: tip\n> inside\n> :::\n")
	if !strings.Contains(html, `<div class="custom-block tip">`) || !strings.Contains(html, "<p>inside</p>") {
		t.Fatalf("container in blockquote failed: %s", html)
	}
}

func TestGFM(t *testing.T) {
	html := render("| Left | Right |\n| :--- | ---: |\n| a | b |\n\n- [x] done\n- [ ] todo\n\n~~gone~~\n\nhttps://example.com\n")
	for _, want := range []string{
		`<th style="text-align:left">Left</th>`,
		`<td style="text-align:right">b</td>`,
		`type="checkbox"`,
		"<del>gone</del>",
		`<a href="https://example.com">https://example.com</a>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
}

func TestCommonMarkExtensions(t *testing.T) {
	html := render("Title\n===\n\n[ref]: /target\n\n[link][ref]\n\n<div>block</div>\n")
	for _, want := range []string{
		`<h1 id="title">Title</h1>`,
		`<a href="/target">link</a>`,
		"<!-- raw HTML omitted -->",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
}
