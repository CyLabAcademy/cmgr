package cmgr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestManager() *Manager {
	mgr := new(Manager)
	mgr.log = newLogger(DISABLED)
	return mgr
}

func TestParseMarkdownNativeSyntax(t *testing.T) {
	mgr := newTestManager()
	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{"backtick inline code", "Use `foo` here.", []string{"`foo`"}},
		{"fenced code block", "```\nhello\n```", []string{"```", "hello"}},
		{"heading", "## A heading", []string{"## A heading"}},
		{"bold and italic", "**bold** and *italic*", []string{"**bold**", "*italic*"}},
		{"unordered list", "- one\n- two", []string{"- one", "- two"}},
		{"ordered list", "1. one\n2. two", []string{"1. one", "2. two"}},
		{"link", "[example](https://example.com)", []string{"[example](https://example.com)"}},
		{"horizontal rule", "before\n\n---\n\nafter", []string{"---"}},
		{"blockquote", "> quoted", []string{"> quoted"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := mgr.parseMarkdown(tt.input)
			if err != nil {
				t.Fatalf("parseMarkdown error: %s", err)
			}
			for _, want := range tt.contains {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q\ngot: %s", want, out)
				}
			}
		})
	}
}

func TestParseMarkdownNormalizesRawHTML(t *testing.T) {
	mgr := newTestManager()
	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{"raw code tag", "Use <code>foo</code> here.", []string{"`foo`"}},
		{"raw anchor tag", `Click <a href="https://example.com">here</a>.`, []string{"[here](https://example.com)"}},
		{"raw emphasis", "<em>italic</em> and <strong>bold</strong> and <del>gone</del>", []string{"_italic_", "**bold**", "~~gone~~"}},
		{"raw heading", "<h2>Section</h2>", []string{"## Section"}},
		{"raw hr", "before<hr>after", []string{"* * *"}},
		{"raw unordered list", "<ul><li>a</li><li>b</li></ul>", []string{"- a", "- b"}},
		{"raw ordered list", "<ol><li>a</li><li>b</li></ol>", []string{"1. a", "2. b"}},
		{"raw pre/code block", "<pre><code>hello\nworld</code></pre>", []string{"```", "hello", "world"}},
		{"raw table", "<table><thead><tr><th>h1</th><th>h2</th></tr></thead><tbody><tr><td>a</td><td>b</td></tr></tbody></table>",
			[]string{"| h1 | h2 |", "|---|---|", "| a | b |"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := mgr.parseMarkdown(tt.input)
			if err != nil {
				t.Fatalf("parseMarkdown error: %s", err)
			}
			for _, want := range tt.contains {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q\ngot: %s", want, out)
				}
			}
			if strings.Contains(out, "raw HTML omitted") {
				t.Errorf("output contains 'raw HTML omitted' placeholder\ngot: %s", out)
			}
		})
	}
}

func TestParseMarkdownStripsUnsupportedHTML(t *testing.T) {
	mgr := newTestManager()
	tests := []struct {
		name     string
		input    string
		excludes []string
	}{
		{"script tag", "before<script>alert('x')</script>after", []string{"<script", "alert("}},
		{"iframe tag", `<iframe src="evil"></iframe>`, []string{"<iframe", "evil"}},
		{"style tag", "<style>body{color:red}</style>", []string{"<style", "color:red"}},
		{"inline event handler", `<a href="x" onclick="evil()">link</a>`, []string{"onclick", "evil()"}},
		// `>` inside a quoted attribute value must not break tag
		// classification — otherwise unsafe attrs ride along verbatim.
		{"gt in quoted attribute", `<a title="x>y" href="z" onclick="evil()">link</a>`, []string{"onclick", "evil()"}},
		{"gt in quoted attribute (single quotes)", `<a title='x>y' onerror='evil()'>link</a>`, []string{"onerror", "evil()"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := mgr.parseMarkdown(tt.input)
			if err != nil {
				t.Fatalf("parseMarkdown error: %s", err)
			}
			for _, bad := range tt.excludes {
				if strings.Contains(out, bad) {
					t.Errorf("output should not contain %q\ngot: %s", bad, out)
				}
			}
		})
	}
}

func TestParseMarkdownPreservesParagraphsAndBreaks(t *testing.T) {
	mgr := newTestManager()
	tests := []struct {
		name     string
		input    string
		contains []string
		excludes []string
	}{
		{
			name:     "paragraph breaks preserved",
			input:    "First paragraph.\n\nSecond paragraph.\n\nThird.",
			contains: []string{"First paragraph.\n\nSecond paragraph.\n\nThird."},
		},
		{
			name:     "md hard break preserved verbatim",
			input:    "Line one  \nLine two\n\nNew para.",
			contains: []string{"Line one  \nLine two", "New para."},
			excludes: []string{"Line one\n\nLine two"},
		},
		{
			name:     "raw <br> preserved",
			input:    "<p>First<br>Second</p>",
			contains: []string{"First<br>Second"},
			excludes: []string{"First\n\nSecond"},
		},
		{
			name:     "list and paragraph boundaries",
			input:    "Intro.\n\n- one\n- two\n\nClose.",
			contains: []string{"Intro.\n\n- one\n- two\n\nClose."},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := mgr.parseMarkdown(tt.input)
			if err != nil {
				t.Fatalf("parseMarkdown error: %s", err)
			}
			for _, want := range tt.contains {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q\ngot: %q", want, out)
				}
			}
			for _, bad := range tt.excludes {
				if strings.Contains(out, bad) {
					t.Errorf("output should not contain %q\ngot: %q", bad, out)
				}
			}
		})
	}
}

// Behaviors at the seam between HTML spans and surrounding markdown.
func TestParseMarkdownHTMLIslandBoundaries(t *testing.T) {
	mgr := newTestManager()
	tests := []struct {
		name     string
		input    string
		contains []string
		excludes []string
	}{
		{
			// Inner HTML converts; outer markdown emphasis passes through.
			name:     "html inside markdown emphasis",
			input:    `*before <em>x</em> after*`,
			contains: []string{`*before `, `_x_`, ` after*`},
		},
		{
			// Fenced code blocks are opaque — no HTML conversion inside.
			name:     "html inside fenced code block is opaque",
			input:    "```\n<script>bad</script>\n```",
			contains: []string{"<script>bad</script>"},
		},
		{
			// Outer span wins; inner span is byte-contained and skipped.
			name:     "nested html collapses to outer span",
			input:    `<a href="x"><strong>bold</strong></a>`,
			contains: []string{"[**bold**](x)"},
			excludes: []string{"<a ", "<strong>", "</strong>", "</a>"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := mgr.parseMarkdown(tt.input)
			if err != nil {
				t.Fatalf("parseMarkdown error: %s", err)
			}
			for _, want := range tt.contains {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q\ngot: %q", want, out)
				}
			}
			for _, bad := range tt.excludes {
				if strings.Contains(out, bad) {
					t.Errorf("output should not contain %q\ngot: %q", bad, out)
				}
			}
		})
	}
}

func TestParseMarkdownMixedSource(t *testing.T) {
	mgr := newTestManager()
	input := "# Title\n\nSome `inline` and <code>raw</code> code, plus [md link](https://md.example) and <a href=\"https://html.example\">html link</a>."
	out, err := mgr.parseMarkdown(input)
	if err != nil {
		t.Fatalf("parseMarkdown error: %s", err)
	}
	wants := []string{
		"# Title",
		"`inline`",
		"`raw`",
		"[md link](https://md.example)",
		"[html link](https://html.example)",
	}
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\ngot: %s", want, out)
		}
	}
}

func TestLoadMarkdownChallengeMixedHTML(t *testing.T) {
	mgr := newTestManager()

	fence := "```"
	content := `# Mixed Content Challenge

- Namespace: cmgr/test
- Type: custom
- Category: Web Exploitation
- Points: 100

## Description

Markdown **bold** alongside <strong>raw HTML bold</strong>.
Inline ` + "`code`" + ` and <code>raw inline code</code> should both render.
Visit <a href="https://example.com">our site</a> or [the docs](https://docs.example.com).

## Details

Bullet list in markdown:

- alpha
- beta

The same list as raw HTML:

<ul>
  <li>gamma</li>
  <li>delta</li>
</ul>

A raw HTML table with a template inside:

<table>
  <thead><tr><th>field</th><th>value</th></tr></thead>
  <tbody><tr><td>flag</td><td>{{flag("default")}}</td></tr></tbody>
</table>

A fenced code block with templates:

` + fence + `
Hostname: {{server}}
Port:     {{port}}
` + fence + `

<hr>

Closing line with <em>emphasis</em> and ~~strikethrough~~.

## Hints

- Plain hint with ` + "`inline code`" + ` inside.
- HTML hint with <code>raw code</code> and <strong>bold text</strong>.

## Tags

- test
- mixed
`

	dir := t.TempDir()
	path := filepath.Join(dir, "problem.md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write problem.md: %s", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat problem.md: %s", err)
	}

	md, err := mgr.loadMarkdownChallenge(path, info)
	if err != nil {
		t.Fatalf("loadMarkdownChallenge error: %s", err)
	}

	if md.Name != "Mixed Content Challenge" {
		t.Errorf("Name = %q, want %q", md.Name, "Mixed Content Challenge")
	}
	if md.Namespace != "cmgr/test" {
		t.Errorf("Namespace = %q, want %q", md.Namespace, "cmgr/test")
	}
	if md.Points != 100 {
		t.Errorf("Points = %d, want 100", md.Points)
	}

	descWants := []string{
		"**bold**",
		"**raw HTML bold**",
		"`code`",
		"`raw inline code`",
		"[our site](https://example.com)",
		"[the docs](https://docs.example.com)",
	}
	for _, want := range descWants {
		if !strings.Contains(md.Description, want) {
			t.Errorf("Description missing %q\ngot: %s", want, md.Description)
		}
	}

	detailWants := []string{
		"- alpha", "- beta",
		"- gamma", "- delta",
		"| field | value |",
		`| flag | {{flag("default")}} |`,
		"```", "Hostname:", "{{server}}", "{{port}}",
		"* * *",
		"_emphasis_",
		"~~strikethrough~~",
	}
	for _, want := range detailWants {
		if !strings.Contains(md.Details, want) {
			t.Errorf("Details missing %q\ngot: %s", want, md.Details)
		}
	}

	if strings.Contains(md.Description, "raw HTML omitted") || strings.Contains(md.Details, "raw HTML omitted") {
		t.Errorf("output contains 'raw HTML omitted' placeholder")
	}
	if strings.Contains(md.Details, "&quot;") {
		t.Errorf("template still contains &quot;\ngot: %s", md.Details)
	}

	if len(md.Hints) != 2 {
		t.Fatalf("expected 2 hints, got %d: %v", len(md.Hints), md.Hints)
	}
	if !strings.Contains(md.Hints[0], "`inline code`") {
		t.Errorf("Hints[0] missing markdown inline code\ngot: %s", md.Hints[0])
	}
	if !strings.Contains(md.Hints[1], "`raw code`") || !strings.Contains(md.Hints[1], "**bold text**") {
		t.Errorf("Hints[1] missing raw HTML rendering\ngot: %s", md.Hints[1])
	}

	wantTags := map[string]bool{"test": true, "mixed": true}
	for _, tag := range md.Tags {
		delete(wantTags, tag)
	}
	if len(wantTags) > 0 {
		t.Errorf("missing tags: %v (got %v)", wantTags, md.Tags)
	}
}

func TestParseMarkdownPreservesTemplateQuotes(t *testing.T) {
	mgr := newTestManager()
	out, err := mgr.parseMarkdown(`Flag: {{flag("default")}}`)
	if err != nil {
		t.Fatalf("parseMarkdown error: %s", err)
	}
	if !strings.Contains(out, `{{flag("default")}}`) {
		t.Errorf("template quotes not preserved verbatim\ngot: %s", out)
	}
	if strings.Contains(out, "&quot;") {
		t.Errorf("output still contains &quot; inside template\ngot: %s", out)
	}
}

func TestParseMarkdownPreservesTemplatesVerbatim(t *testing.T) {
	mgr := newTestManager()
	// Each input must round-trip with the template substring intact —
	// no backslash-escapes on `_`, no HTML entity encoding on quotes,
	// no Markdown emphasis from `_` pairs inside the template.
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"url_for single quotes", "Found {{url_for('time.txt', 'here')}}.", "{{url_for('time.txt', 'here')}}"},
		{"url_for double quotes", `Find {{url_for("lockbox", "here")}} now.`, `{{url_for("lockbox", "here")}}`},
		{"url_for dotted filename", "Get {{url_for('disks.tar.gz', 'here')}} now.", "{{url_for('disks.tar.gz', 'here')}}"},
		{"url_for mixed-case filename", "See {{url_for('BinEx101', 'program')}}.", "{{url_for('BinEx101', 'program')}}"},
		{"lookup with underscore key", `User: {{lookup("user_name")}}`, `{{lookup("user_name")}}`},
		{"bare server/port", "Connect to {{server}}:{{port}}", "{{server}}"},
		{"template in list item", "- It is here: {{url_for('time.txt', 'here')}}.", "{{url_for('time.txt', 'here')}}"},
		{"same template twice", "{{server}} then {{server}} again", "{{server}}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := mgr.parseMarkdown(tt.input)
			if err != nil {
				t.Fatalf("parseMarkdown error: %s", err)
			}
			if !strings.Contains(out, tt.want) {
				t.Errorf("output missing %q\ngot: %s", tt.want, out)
			}
			if strings.Contains(out, `\_`) {
				t.Errorf("output contains escaped underscore \\_\ngot: %s", out)
			}
			if strings.Contains(out, "&quot;") || strings.Contains(out, "&#39;") {
				t.Errorf("output contains HTML-encoded quote\ngot: %s", out)
			}
			if strings.Contains(out, "@@@") {
				t.Errorf("placeholder leaked into output\ngot: %s", out)
			}
		})
	}
}

func TestParseMarkdownPassesThroughVerbatim(t *testing.T) {
	mgr := newTestManager()
	// Markdown content outside of HTML tags must survive the parser
	// untouched. No emphasis-delimiter substitution, no backslash escapes
	// added, no whitespace reflowing, no entity encoding.
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"inline math", "Energy is $E = mc^2$ at rest.", "$E = mc^2$"},
		{"subscript math", "Solve for $x_1$ and $x_2$.", "$x_1$"},
		{"display math", "Display:\n\n$$\\sum_{i=1}^{n} a_i$$\n\nDone.", "$$\\sum_{i=1}^{n} a_i$$"},
		{"math with asterisk", "Product: $a*b*c$ done.", "$a*b*c$"},
		{"backslash escape", `Cost is \$5 today.`, `\$5`},
		{"escaped underscore", `Use foo\_bar here.`, `foo\_bar`},
		{"asterisk italic verbatim", "This is *italic* not _italic_.", "*italic*"},
		{"underscore italic verbatim", "This is _italic_ not *italic*.", "_italic_"},
		{"hr verbatim", "before\n\n---\n\nafter", "---"},
		{"hr alt syntax verbatim", "before\n\n***\n\nafter", "***"},
		{"hard break verbatim", "Line one  \nLine two", "Line one  \nLine two"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := mgr.parseMarkdown(tt.input)
			if err != nil {
				t.Fatalf("parseMarkdown error: %s", err)
			}
			if !strings.Contains(out, tt.want) {
				t.Errorf("output missing %q\ngot: %q", tt.want, out)
			}
		})
	}
}

// Inputs with no HTML tags must round-trip identically (modulo outer
// TrimSpace). This is the architectural guarantee that LaTeX, math,
// templates, escapes etc. survive untouched.
func TestParseMarkdownNoHTMLIsIdentity(t *testing.T) {
	mgr := newTestManager()
	inputs := []string{
		"Plain text with $x_1$ and $x_2$ subscripts.",
		"Display:\n\n$$\\sum_{i=1}^{n} a_i \\cdot b_i$$\n\nEnd.",
		"Asterisk math: $a*b*c$, brace-flanked: ${a}_b_{c}$, comparison: $x < y$ and $a \\leq b$.",
		"Greek: $\\alpha, \\beta, \\gamma$. Operators: $\\sum$, $\\int$, $\\prod$.",
		"Frac and sub: $\\frac{x_1}{y_1}$, double sub: $a_{i,j}^{k+1}$.",
		`Backslash escapes: \$5, \_under, \*star, \[bracket\].`,
		"Both emphasis forms: *one* and _two_ and **three** and __four__.",
		"Hard break  \nbetween lines.",
		"Horizontal rules: ---, ***, ___, three flavors.",
		"Code: `inline` and\n\n```\nblock with $x_1$\n```\n\ndone.",
		"Connect to {{server}}:{{port}} for $\\pi$ secrets.",
		"List:\n\n- math: $\\pi r^2$\n- code: `printf(\"%d\\n\", x)`\n- combo: $E=mc^2$\n",
		"> Quoted: $\\int_0^\\infty e^{-x} dx = 1$.\n> Second quoted line with $x_1$.",
	}
	for _, input := range inputs {
		out, err := mgr.parseMarkdown(input)
		if err != nil {
			t.Fatalf("parseMarkdown(%q): %s", input, err)
		}
		want := strings.TrimSpace(input)
		if out != want {
			t.Errorf("not identity:\ninput:  %q\noutput: %q", input, out)
		}
	}
}

func TestParseBool(t *testing.T) {
	trueCases := []string{"yes", "YES", "Yes", "true", "TRUE", "True", "1", "t", "T", "y", "Y"}
	for _, tc := range trueCases {
		val, err := parseBool(tc)
		if err != nil {
			t.Errorf("parseBool(%q) returned error: %s", tc, err)
		}
		if !val {
			t.Errorf("parseBool(%q) = false, want true", tc)
		}
	}

	falseCases := []string{"no", "NO", "No", "false", "FALSE", "False", "0", "f", "F", "n", "N"}
	for _, tc := range falseCases {
		val, err := parseBool(tc)
		if err != nil {
			t.Errorf("parseBool(%q) returned error: %s", tc, err)
		}
		if val {
			t.Errorf("parseBool(%q) = true, want false", tc)
		}
	}

	invalidCases := []string{"maybe", "2", "yep", "nope", "", "tru", "fals"}
	for _, tc := range invalidCases {
		_, err := parseBool(tc)
		if err == nil {
			t.Errorf("parseBool(%q) should have returned error", tc)
		}
	}
}

func TestSectionRegex(t *testing.T) {
	tests := []struct {
		input   string
		matches bool
		section string
	}{
		{"## Description", true, "Description"},
		{"## Hints", true, "Hints"},
		{"## Challenge Options", true, "Challenge Options"},
		{"##Tags", true, "Tags"},
		{"# Name", false, ""},
		{"not a section", false, ""},
		{"## spaces after", true, "spaces after"},
	}

	for _, tt := range tests {
		match := sectionRe.FindStringSubmatch(tt.input)
		if tt.matches && match == nil {
			t.Errorf("expected %q to match section regex", tt.input)
		} else if !tt.matches && match != nil {
			t.Errorf("expected %q to not match section regex, got %v", tt.input, match)
		} else if tt.matches && match[1] != tt.section {
			t.Errorf("expected section %q, got %q for input %q", tt.section, match[1], tt.input)
		}
	}
}

func TestKvLineRegex(t *testing.T) {
	tests := []struct {
		input string
		key   string
		value string
		match bool
	}{
		{"- type: custom", "type", "custom", true},
		{"  - namespace: picoctf", "namespace", "picoctf", true},
		{"  - points: 100", "points", "100", true},
		{"- category: Web Exploitation", "category", "Web Exploitation", true},
		{"- templatable: true", "templatable", "true", true},
		{"not a kv line", "", "", false},
		{"- : value", "", "", false},
	}

	for _, tt := range tests {
		match := kvLineRe.FindStringSubmatch(tt.input)
		if tt.match && match == nil {
			t.Errorf("expected %q to match kvLine regex", tt.input)
		} else if !tt.match && match != nil {
			t.Errorf("expected %q to not match kvLine regex", tt.input)
		} else if tt.match {
			if match[1] != tt.key {
				t.Errorf("expected key %q, got %q for input %q", tt.key, match[1], tt.input)
			}
			if match[2] != tt.value {
				t.Errorf("expected value %q, got %q for input %q", tt.value, match[2], tt.input)
			}
		}
	}
}

func TestTagLineRegex(t *testing.T) {
	tests := []struct {
		input string
		tag   string
		match bool
	}{
		{"- web", "web", true},
		{"  - crypto", "crypto", true},
		{"- forensics", "forensics", true},
		{"not a tag", "", false},
		{"- two words", "", false},
	}

	for _, tt := range tests {
		match := tagLineRe.FindStringSubmatch(tt.input)
		if tt.match && match == nil {
			t.Errorf("expected %q to match tagLine regex", tt.input)
		} else if !tt.match && match != nil {
			t.Errorf("expected %q to not match tagLine regex, got %v", tt.input, match)
		} else if tt.match && match[1] != tt.tag {
			t.Errorf("expected tag %q, got %q for input %q", tt.tag, match[1], tt.input)
		}
	}
}

// TestLoadMarkdownChallengeFailsOnSectionError verifies that an error while
// processing a markdown section — here a duplicate mapping key, which yaml v3
// rejects — fails the whole load rather than being logged and swallowed. A
// swallowed error would load the challenge with zeroed container options and
// deploy it without its declared hardening.
func TestLoadMarkdownChallengeFailsOnSectionError(t *testing.T) {
	mgr := newTestManager()

	content := `# Dup Key Challenge

- Namespace: cmgr/test
- Type: custom
- Category: test
- Points: 1

## Description

A challenge.

## Challenge Options

` + "```yaml" + `
memory: 512m
memory: 1g
` + "```" + `
`

	dir := t.TempDir()
	path := filepath.Join(dir, "problem.md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write problem.md: %s", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat problem.md: %s", err)
	}

	if _, err := mgr.loadMarkdownChallenge(path, info); err == nil {
		t.Fatal("expected loadMarkdownChallenge to fail on duplicate challenge-options key, got nil error")
	}
}

// loadOptionsFixture writes a problem.md whose "challenge options" section is
// body, verbatim, and loads it.
func loadOptionsFixture(t *testing.T, body string) (*ChallengeMetadata, error) {
	t.Helper()
	content := "# Options Challenge\n\n- Namespace: cmgr/test\n- Type: custom\n\n## Description\n\nA challenge.\n\n## Challenge Options\n\n" + body
	path := filepath.Join(t.TempDir(), "problem.md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write problem.md: %s", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat problem.md: %s", err)
	}
	return newTestManager().loadMarkdownChallenge(path, info)
}

// A fence problem used to be overwritten by the parse of an empty range, which
// loaded the challenge with no options at all.
func TestLoadMarkdownChallengeFailsOnBadOptionsFence(t *testing.T) {
	for name, body := range map[string]string{
		"unclosed":        "```yaml\nmemory: 512m\n",
		"unopened":        "memory: 512m\n```\n",
		"two blocks":      "```yaml\nmemory: 512m\n```\n\n```yaml\npidslimit: 64\n```\n",
		"close then open": "```\nmemory: 512m\n```yaml\n",
	} {
		t.Run(name, func(t *testing.T) {
			if md, err := loadOptionsFixture(t, body); err == nil {
				t.Fatalf("expected the load to fail, got options %+v", md.ChallengeOptions.ContainerOptions)
			}
		})
	}
}

// Fences are matched trimmed: a CRLF file or a trailing space on a fence still
// delimits the block, and its options apply.
func TestLoadMarkdownChallengeOptionsFenceTolerance(t *testing.T) {
	for name, body := range map[string]string{
		"crlf":           "```yaml\r\nmemory: 512m\r\npidslimit: 64\r\n```\r\n",
		"trailing space": "```yaml \nmemory: 512m\npidslimit: 64\n``` \n",
	} {
		t.Run(name, func(t *testing.T) {
			md, err := loadOptionsFixture(t, body)
			if err != nil {
				t.Fatalf("load failed: %s", err)
			}
			opts := md.ChallengeOptions.ContainerOptions
			if opts.Memory != "512m" || opts.PidsLimit != 64 {
				t.Fatalf("options did not apply: memory=%q pidslimit=%d", opts.Memory, opts.PidsLimit)
			}
		})
	}
}

func loadHeaderFixture(t *testing.T, header string) (*ChallengeMetadata, error) {
	t.Helper()
	content := "# Header Challenge\n\n- Namespace: cmgr/test\n- Type: custom\n" + header + "\n## Description\n\nA challenge.\n"
	path := filepath.Join(t.TempDir(), "problem.md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write problem.md: %s", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat problem.md: %s", err)
	}
	return newTestManager().loadMarkdownChallenge(path, info)
}

// A header value that does not parse, or a header line that is not a
// '- key: value' bullet, used to load the challenge with the field at its
// zero value.
func TestLoadMarkdownChallengeFailsOnBadHeaderValue(t *testing.T) {
	for _, line := range []string{"- Points: ten", "- MaxUsers: x", "- Templatable: maybe", "* Points: 100", "Points are doubled this week"} {
		t.Run(line, func(t *testing.T) {
			if md, err := loadHeaderFixture(t, line+"\n"); err == nil {
				t.Fatalf("expected the load to fail, got points=%d maxusers=%d templatable=%v", md.Points, md.MaxUsers, md.Templatable)
			}
		})
	}
}

// An unknown key, such as one a newer loader understands, is ignored.
func TestLoadMarkdownChallengeIgnoresUnknownHeaderKey(t *testing.T) {
	md, err := loadHeaderFixture(t, "- Points: 50\n- Unknown: value\n")
	if err != nil {
		t.Fatalf("load failed: %s", err)
	}
	if md.Points != 50 {
		t.Fatalf("points = %d, want 50", md.Points)
	}
}

// TestDifficulty verifies that a declared difficulty is read in any case and
// stored lower-cased, and that validation admits only the three levels or
// none at all.
func TestDifficulty(t *testing.T) {
	md, err := loadHeaderFixture(t, "- Difficulty: Hard\n")
	if err != nil {
		t.Fatalf("loadMarkdownChallenge failed: %s", err)
	}
	if md.Difficulty != "hard" {
		t.Errorf("expected difficulty 'hard', got %q", md.Difficulty)
	}

	mgr := newTestManager()
	for _, tc := range []struct {
		difficulty string
		valid      bool
	}{
		{"", true},
		{"easy", true},
		{"medium", true},
		{"hard", true},
		{"insane", false},
		{"1", false},
	} {
		md := &ChallengeMetadata{Name: "Difficulty Challenge", Difficulty: tc.difficulty}
		err := mgr.validateMetadata(md)
		if tc.valid && err != nil {
			t.Errorf("difficulty %q: expected valid, got %s", tc.difficulty, err)
		}
		if !tc.valid && err == nil {
			t.Errorf("difficulty %q: expected an error, got nil", tc.difficulty)
		}
	}
}
