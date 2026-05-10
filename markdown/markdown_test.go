// SPDX-License-Identifier: Unlicense OR MIT

package markdown

import (
	"image/color"
	"strings"
	"testing"

	"github.com/nanorele/gio/font"
	"github.com/nanorele/gio/unit"

	"github.com/nanorele/gio-x/richtext"
)

// joinContent concatenates the Content of all spans into a single string.
func joinContent(spans []richtext.SpanStyle) string {
	var b strings.Builder
	for _, s := range spans {
		b.WriteString(s.Content)
	}
	return b.String()
}

// findSpan returns the first span whose Content equals exactly the given
// string, or nil if none is found.
func findSpan(spans []richtext.SpanStyle, content string) *richtext.SpanStyle {
	for i := range spans {
		if spans[i].Content == content {
			return &spans[i]
		}
	}
	return nil
}

// findSpanContaining returns the first span whose Content contains the
// given substring, or nil.
func findSpanContaining(spans []richtext.SpanStyle, sub string) *richtext.SpanStyle {
	for i := range spans {
		if strings.Contains(spans[i].Content, sub) {
			return &spans[i]
		}
	}
	return nil
}

// TestNewRenderer ensures NewRenderer wires up a usable renderer and that
// its internal node renderer/markdown engine are populated.
func TestNewRenderer(t *testing.T) {
	r := NewRenderer()
	if r == nil {
		t.Fatal("NewRenderer returned nil")
	}
	if r.md == nil {
		t.Error("renderer.md is nil")
	}
	if r.nr == nil {
		t.Error("renderer.nr is nil")
	}
}

// TestMetadataURLConstant asserts the documented metadata key value.
// Downstream consumers depend on this constant value to look up URLs
// from interactive spans.
func TestMetadataURLConstant(t *testing.T) {
	if MetadataURL != "url" {
		t.Errorf("MetadataURL = %q, want %q", MetadataURL, "url")
	}
}

// TestRenderEmpty verifies that empty input does not error and yields
// no spans (or only empty content).
func TestRenderEmpty(t *testing.T) {
	r := NewRenderer()
	spans, err := r.Render(nil)
	if err != nil {
		t.Fatalf("Render(nil) returned error: %v", err)
	}
	if got := joinContent(spans); got != "" {
		t.Errorf("expected empty output, got %q", got)
	}

	spans, err = r.Render([]byte(""))
	if err != nil {
		t.Fatalf("Render(\"\") returned error: %v", err)
	}
	if got := joinContent(spans); got != "" {
		t.Errorf("expected empty output, got %q", got)
	}
}

// TestRenderPlainParagraph checks that a single plain-text paragraph round
// trips through the renderer producing a span containing the text.
func TestRenderPlainParagraph(t *testing.T) {
	r := NewRenderer()
	spans, err := r.Render([]byte("hello world"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if !strings.Contains(joinContent(spans), "hello world") {
		t.Errorf("output missing input text: %q", joinContent(spans))
	}
}

// TestRenderDefaults verifies that the renderer fills in sensible defaults
// for size, color, and the interactive color when the Config is left as
// the zero value, by inspecting the rendered spans (Render does not mutate
// r.Config — defaults live in the local cfg used per call).
func TestRenderDefaults(t *testing.T) {
	r := NewRenderer()
	spans, err := r.Render([]byte("# Heading\n\nbody text"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	body := findSpan(spans, "body text")
	if body == nil {
		t.Fatalf("missing body span; got: %+v", spans)
	}
	if body.Size != unit.Sp(16) {
		t.Errorf("default body Size = %v, want 16", body.Size)
	}
	black := color.NRGBA{A: 255}
	if body.Color != black {
		t.Errorf("default body Color = %v, want %v", body.Color, black)
	}
	heading := findSpan(spans, "Heading")
	if heading == nil {
		t.Fatalf("missing heading span; got: %+v", spans)
	}
	// H1 default chain: 16 → H6=19 → H5=23 → H4=28 → H3=34 → H2=41 → H1=49.
	if heading.Size <= body.Size {
		t.Errorf("H1 Size (%v) should exceed body Size (%v)", heading.Size, body.Size)
	}
}

// TestRenderHeadingSize checks that a heading produces spans whose Size
// matches the configured heading size.
func TestRenderHeadingSize(t *testing.T) {
	r := NewRenderer()
	r.Config.DefaultSize = 10
	r.Config.H1Size = 30
	r.Config.H2Size = 25
	spans, err := r.Render([]byte("# Heading One\n\nbody"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	headingSpan := findSpan(spans, "Heading One")
	if headingSpan == nil {
		t.Fatalf("missing heading span; got: %+v", spans)
	}
	if headingSpan.Size != unit.Sp(30) {
		t.Errorf("H1 span Size = %v, want 30", headingSpan.Size)
	}
	bodySpan := findSpan(spans, "body")
	if bodySpan == nil {
		t.Fatalf("missing body span; got: %+v", spans)
	}
	if bodySpan.Size != unit.Sp(10) {
		t.Errorf("body span Size = %v, want 10 (DefaultSize)", bodySpan.Size)
	}
}

// TestRenderHeadingLevels checks that all six heading levels select the
// configured size for their level.
func TestRenderHeadingLevels(t *testing.T) {
	r := NewRenderer()
	r.Config.DefaultSize = 10
	r.Config.H1Size = 60
	r.Config.H2Size = 50
	r.Config.H3Size = 40
	r.Config.H4Size = 30
	r.Config.H5Size = 25
	r.Config.H6Size = 20
	src := "# h1\n\n## h2\n\n### h3\n\n#### h4\n\n##### h5\n\n###### h6\n"
	spans, err := r.Render([]byte(src))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	cases := []struct {
		text string
		size unit.Sp
	}{
		{"h1", 60},
		{"h2", 50},
		{"h3", 40},
		{"h4", 30},
		{"h5", 25},
		{"h6", 20},
	}
	for _, c := range cases {
		s := findSpan(spans, c.text)
		if s == nil {
			t.Errorf("missing span for heading %q", c.text)
			continue
		}
		if s.Size != c.size {
			t.Errorf("heading %q: Size = %v, want %v", c.text, s.Size, c.size)
		}
	}
}

// TestRenderBold ensures **bold** text is emitted with font.Bold weight and
// that subsequent text reverts to font.Normal.
func TestRenderBold(t *testing.T) {
	r := NewRenderer()
	spans, err := r.Render([]byte("plain **bolded** tail"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	bold := findSpan(spans, "bolded")
	if bold == nil {
		t.Fatalf("missing bolded span; got: %+v", spans)
	}
	if bold.Font.Weight != font.Bold {
		t.Errorf("bold span weight = %v, want %v", bold.Font.Weight, font.Bold)
	}
	tail := findSpan(spans, " tail")
	if tail == nil {
		t.Fatalf("missing tail span; got: %+v", spans)
	}
	if tail.Font.Weight != font.Normal {
		t.Errorf("tail weight = %v, want %v after closing emphasis",
			tail.Font.Weight, font.Normal)
	}
}

// TestRenderItalic ensures *italic* text is emitted with font.Italic style
// and that subsequent text reverts to font.Regular.
func TestRenderItalic(t *testing.T) {
	r := NewRenderer()
	spans, err := r.Render([]byte("plain *slanted* tail"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	ital := findSpan(spans, "slanted")
	if ital == nil {
		t.Fatalf("missing italic span; got: %+v", spans)
	}
	if ital.Font.Style != font.Italic {
		t.Errorf("italic span style = %v, want %v", ital.Font.Style, font.Italic)
	}
	tail := findSpan(spans, " tail")
	if tail == nil {
		t.Fatalf("missing tail span; got: %+v", spans)
	}
	if tail.Font.Style != font.Regular {
		t.Errorf("tail style = %v, want %v after closing emphasis",
			tail.Font.Style, font.Regular)
	}
}

// TestRenderCodeSpan ensures inline `code` is emitted with the monospace
// font from Config.
func TestRenderCodeSpan(t *testing.T) {
	r := NewRenderer()
	r.Config.MonospaceFont = font.Font{Typeface: "Courier"}
	spans, err := r.Render([]byte("a `snippet` b"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	code := findSpan(spans, "snippet")
	if code == nil {
		t.Fatalf("missing code span; got: %+v", spans)
	}
	if code.Font.Typeface != "Courier" {
		t.Errorf("code span typeface = %q, want Courier", code.Font.Typeface)
	}
}

// TestRenderFencedCodeBlock ensures fenced ``` ... ``` blocks emit each
// inner line and use the monospace font.
func TestRenderFencedCodeBlock(t *testing.T) {
	r := NewRenderer()
	r.Config.MonospaceFont = font.Font{Typeface: "Mono"}
	src := "```\nline one\nline two\n```\n"
	spans, err := r.Render([]byte(src))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	one := findSpanContaining(spans, "line one")
	two := findSpanContaining(spans, "line two")
	if one == nil {
		t.Fatalf("missing 'line one' span; got: %+v", spans)
	}
	if two == nil {
		t.Fatalf("missing 'line two' span; got: %+v", spans)
	}
	if one.Font.Typeface != "Mono" {
		t.Errorf("fenced line typeface = %q, want Mono", one.Font.Typeface)
	}
	if two.Font.Typeface != "Mono" {
		t.Errorf("fenced line typeface = %q, want Mono", two.Font.Typeface)
	}
}

// TestRenderLink checks that [text](url) produces an interactive span with
// the configured InteractiveColor, and that the trailing text reverts to
// non-interactive defaults.
func TestRenderLink(t *testing.T) {
	r := NewRenderer()
	r.Config.InteractiveColor = color.NRGBA{R: 1, G: 2, B: 3, A: 255}
	r.Config.DefaultColor = color.NRGBA{R: 9, G: 9, B: 9, A: 255}
	spans, err := r.Render([]byte("see [click here](https://example.com) ok"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	linkSpan := findSpan(spans, "click here")
	if linkSpan == nil {
		t.Fatalf("missing link text span; got: %+v", spans)
	}
	if !linkSpan.Interactive {
		t.Error("link span should be Interactive")
	}
	if linkSpan.Color != r.Config.InteractiveColor {
		t.Errorf("link Color = %v, want %v", linkSpan.Color, r.Config.InteractiveColor)
	}
	tail := findSpan(spans, " ok")
	if tail == nil {
		t.Fatalf("missing tail span; got: %+v", spans)
	}
	if tail.Interactive {
		t.Error("tail span should not be Interactive after link closes")
	}
	if tail.Color != r.Config.DefaultColor {
		t.Errorf("tail Color = %v, want %v (DefaultColor)",
			tail.Color, r.Config.DefaultColor)
	}
}

// TestRenderAutoLink checks that <https://example.com> renders the URL as
// the span content using the InteractiveColor.
func TestRenderAutoLink(t *testing.T) {
	r := NewRenderer()
	r.Config.InteractiveColor = color.NRGBA{R: 7, G: 7, B: 7, A: 255}
	spans, err := r.Render([]byte("visit <https://example.com> today"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	link := findSpan(spans, "https://example.com")
	if link == nil {
		t.Fatalf("missing autolink span; got: %+v", spans)
	}
	if link.Color != r.Config.InteractiveColor {
		t.Errorf("autolink Color = %v, want %v", link.Color, r.Config.InteractiveColor)
	}
}

// TestRenderRawURLDetection verifies that a bare URL embedded in prose is
// detected by the urlExp pre-processor and styled as an interactive link.
func TestRenderRawURLDetection(t *testing.T) {
	r := NewRenderer()
	wantColor := color.NRGBA{R: 5, G: 5, B: 5, A: 255}
	r.Config.InteractiveColor = wantColor
	spans, err := r.Render([]byte("go to https://example.org and read"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	link := findSpan(spans, "https://example.org")
	if link == nil {
		t.Fatalf("expected raw URL to become interactive span; got: %+v", spans)
	}
	if !link.Interactive {
		t.Error("auto-detected URL span should be Interactive")
	}
	if link.Color != wantColor {
		t.Errorf("raw URL Color = %v, want %v", link.Color, wantColor)
	}
}

// TestRenderUnorderedList ensures unordered list items are rendered with
// a bullet prefix span.
func TestRenderUnorderedList(t *testing.T) {
	r := NewRenderer()
	src := "- alpha\n- beta\n"
	spans, err := r.Render([]byte(src))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	bullets := 0
	for _, s := range spans {
		if strings.Contains(s.Content, "•") {
			bullets++
		}
	}
	if bullets != 2 {
		t.Errorf("expected 2 bullet markers, got %d (spans=%+v)", bullets, spans)
	}
	if !strings.Contains(joinContent(spans), "alpha") ||
		!strings.Contains(joinContent(spans), "beta") {
		t.Errorf("missing list item text: %q", joinContent(spans))
	}
}

// TestRenderOrderedList ensures ordered list items are rendered with
// numbered prefix spans starting at 1 and incrementing.
func TestRenderOrderedList(t *testing.T) {
	r := NewRenderer()
	src := "1. one\n2. two\n3. three\n"
	spans, err := r.Render([]byte(src))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	want := []string{" 1. ", " 2. ", " 3. "}
	for _, w := range want {
		if findSpan(spans, w) == nil {
			t.Errorf("missing ordered prefix %q in spans=%+v", w, spans)
		}
	}
	full := joinContent(spans)
	if !strings.Contains(full, "one") || !strings.Contains(full, "two") ||
		!strings.Contains(full, "three") {
		t.Errorf("missing list item text in %q", full)
	}
}

// TestRenderParagraphSeparation ensures successive paragraphs are
// separated by a blank line (a "\n\n" span) so that they wrap to distinct
// visual paragraphs.
func TestRenderParagraphSeparation(t *testing.T) {
	r := NewRenderer()
	src := "first para\n\nsecond para\n"
	spans, err := r.Render([]byte(src))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	full := joinContent(spans)
	if !strings.Contains(full, "first para") || !strings.Contains(full, "second para") {
		t.Fatalf("missing paragraph text: %q", full)
	}
	// The renderer should insert a synthetic span containing newlines
	// between the two paragraphs.
	gap := strings.Index(full, "first para") + len("first para")
	end := strings.Index(full, "second para")
	if gap >= end {
		t.Fatalf("paragraphs not in expected order: %q", full)
	}
	between := full[gap:end]
	if !strings.Contains(between, "\n\n") {
		t.Errorf("expected \\n\\n between paragraphs, got %q", between)
	}
}

// TestRenderMultipleCalls ensures the renderer can be reused. The second
// call must not include leftover spans from the first.
func TestRenderMultipleCalls(t *testing.T) {
	r := NewRenderer()
	first, err := r.Render([]byte("alpha"))
	if err != nil {
		t.Fatalf("first Render error: %v", err)
	}
	if !strings.Contains(joinContent(first), "alpha") {
		t.Fatalf("first render missing 'alpha': %q", joinContent(first))
	}
	second, err := r.Render([]byte("bravo"))
	if err != nil {
		t.Fatalf("second Render error: %v", err)
	}
	got := joinContent(second)
	if strings.Contains(got, "alpha") {
		t.Errorf("second render leaked first-render content: %q", got)
	}
	if !strings.Contains(got, "bravo") {
		t.Errorf("second render missing 'bravo': %q", got)
	}
}

// TestUpdateCurrentFontReset checks the documented reset behaviour: when
// every field of the supplied font is the zero value, the Current font is
// reset to the zero value rather than left unchanged.
func TestUpdateCurrentFontReset(t *testing.T) {
	g := newNodeRenderer()
	// Pre-populate Current.Font with non-zero attributes.
	g.Current.Font = font.Font{
		Typeface: "Foo",
		Style:    font.Italic,
		Weight:   font.Bold,
	}
	g.UpdateCurrentFont(font.Font{})
	if g.Current.Font != (font.Font{}) {
		t.Errorf("UpdateCurrentFont(zero) did not reset; got %+v", g.Current.Font)
	}
}

// TestUpdateCurrentFontPartial verifies that non-zero fields override the
// matching field on Current.Font but other fields are left untouched.
func TestUpdateCurrentFontPartial(t *testing.T) {
	g := newNodeRenderer()
	g.Current.Font = font.Font{Typeface: "Old", Style: font.Italic}
	g.UpdateCurrentFont(font.Font{Weight: font.Bold})
	if g.Current.Font.Typeface != "Old" {
		t.Errorf("Typeface lost: %+v", g.Current.Font)
	}
	if g.Current.Font.Style != font.Italic {
		t.Errorf("Style lost: %+v", g.Current.Font)
	}
	if g.Current.Font.Weight != font.Bold {
		t.Errorf("Weight not applied: %+v", g.Current.Font)
	}
}

// TestUpdateCurrentSizeAndColor exercises the simple field setters.
func TestUpdateCurrentSizeAndColor(t *testing.T) {
	g := newNodeRenderer()
	g.UpdateCurrentSize(unit.Sp(42))
	if g.Current.Size != unit.Sp(42) {
		t.Errorf("Size = %v, want 42", g.Current.Size)
	}
	c := color.NRGBA{R: 1, G: 2, B: 3, A: 4}
	g.UpdateCurrentColor(c)
	if g.Current.Color != c {
		t.Errorf("Color = %v, want %v", g.Current.Color, c)
	}
}

// TestCommitCurrentDeepCopiesContent verifies that mutating Current after
// a commit does not retroactively mutate the previously committed span.
func TestCommitCurrentDeepCopiesContent(t *testing.T) {
	g := newNodeRenderer()
	g.Current.Content = "first"
	g.CommitCurrent()
	g.Current.Content = "second"
	g.CommitCurrent()
	if len(g.TextObjects) != 2 {
		t.Fatalf("len(TextObjects) = %d, want 2", len(g.TextObjects))
	}
	if g.TextObjects[0].Content != "first" {
		t.Errorf("TextObjects[0].Content = %q, want %q",
			g.TextObjects[0].Content, "first")
	}
	if g.TextObjects[1].Content != "second" {
		t.Errorf("TextObjects[1].Content = %q, want %q",
			g.TextObjects[1].Content, "second")
	}
}

// TestAppendNewlineEmpty ensures AppendNewline is a no-op when no spans
// have yet been committed.
func TestAppendNewlineEmpty(t *testing.T) {
	g := newNodeRenderer()
	g.AppendNewline() // must not panic.
	if len(g.TextObjects) != 0 {
		t.Errorf("AppendNewline on empty list created %d spans", len(g.TextObjects))
	}
}

// TestAppendNewlineAppendsToLast verifies the newline is appended to the
// most-recently-committed span only.
func TestAppendNewlineAppendsToLast(t *testing.T) {
	g := newNodeRenderer()
	g.Current.Content = "alpha"
	g.CommitCurrent()
	g.Current.Content = "beta"
	g.CommitCurrent()
	g.AppendNewline()
	if g.TextObjects[0].Content != "alpha" {
		t.Errorf("first span mutated: %q", g.TextObjects[0].Content)
	}
	if g.TextObjects[1].Content != "beta\n" {
		t.Errorf("last span = %q, want %q", g.TextObjects[1].Content, "beta\n")
	}
}

// TestEnsureSeparationFromPreviousEmpty ensures that EnsureSeparation is a
// no-op when no spans have been committed.
func TestEnsureSeparationFromPreviousEmpty(t *testing.T) {
	g := newNodeRenderer()
	g.EnsureSeparationFromPrevious()
	if len(g.TextObjects) != 0 {
		t.Errorf("EnsureSeparationFromPrevious on empty list created %d spans",
			len(g.TextObjects))
	}
}

// TestEnsureSeparationFromPreviousNoTrailingNewline ensures a "\n\n" span
// is appended when the last span has no trailing newline.
func TestEnsureSeparationFromPreviousNoTrailingNewline(t *testing.T) {
	g := newNodeRenderer()
	g.Current.Content = "abc"
	g.CommitCurrent()
	g.EnsureSeparationFromPrevious()
	if len(g.TextObjects) != 2 {
		t.Fatalf("expected 2 spans after EnsureSeparation, got %d", len(g.TextObjects))
	}
	if g.TextObjects[1].Content != "\n\n" {
		t.Errorf("separator span = %q, want %q", g.TextObjects[1].Content, "\n\n")
	}
}

// TestEnsureSeparationFromPreviousSingleNewline ensures only a single
// "\n" is appended when the last span already ends in one newline.
func TestEnsureSeparationFromPreviousSingleNewline(t *testing.T) {
	g := newNodeRenderer()
	g.Current.Content = "abc\n"
	g.CommitCurrent()
	g.EnsureSeparationFromPrevious()
	if len(g.TextObjects) != 2 {
		t.Fatalf("expected 2 spans after EnsureSeparation, got %d", len(g.TextObjects))
	}
	if g.TextObjects[1].Content != "\n" {
		t.Errorf("separator span = %q, want %q", g.TextObjects[1].Content, "\n")
	}
}

// TestEnsureSeparationFromPreviousAlreadySeparated ensures that no extra
// span is added when the previous one already has a trailing blank line.
func TestEnsureSeparationFromPreviousAlreadySeparated(t *testing.T) {
	g := newNodeRenderer()
	g.Current.Content = "abc\n\n"
	g.CommitCurrent()
	g.EnsureSeparationFromPrevious()
	if len(g.TextObjects) != 1 {
		t.Errorf("expected 1 span (no extra separator), got %d: %+v",
			len(g.TextObjects), g.TextObjects)
	}
}

// TestResultClearsState ensures Result returns the accumulated spans and
// clears the internal slice so subsequent Render calls start fresh.
func TestResultClearsState(t *testing.T) {
	g := newNodeRenderer()
	g.Current.Content = "x"
	g.CommitCurrent()
	out := g.Result()
	if len(out) != 1 {
		t.Errorf("first Result returned %d spans, want 1", len(out))
	}
	if g.TextObjects != nil {
		t.Errorf("Result did not clear TextObjects, got %v", g.TextObjects)
	}
	out2 := g.Result()
	if len(out2) != 0 {
		t.Errorf("second Result returned %d spans, want 0", len(out2))
	}
}

// TestRenderCustomDefaultColor ensures a non-zero DefaultColor in Config
// is honoured (the renderer must not overwrite an explicitly provided
// color).
func TestRenderCustomDefaultColor(t *testing.T) {
	r := NewRenderer()
	r.Config.DefaultColor = color.NRGBA{R: 100, G: 110, B: 120, A: 255}
	spans, err := r.Render([]byte("plain"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	s := findSpan(spans, "plain")
	if s == nil {
		t.Fatalf("missing 'plain' span; got: %+v", spans)
	}
	if s.Color != r.Config.DefaultColor {
		t.Errorf("plain span Color = %v, want %v", s.Color, r.Config.DefaultColor)
	}
}

// TestURLExpDoesNotMatchInsideMarkdownLink ensures the auto-URL regex
// does not double-replace a URL that is already part of [text](url)
// syntax, which would otherwise produce malformed markdown.
func TestURLExpDoesNotMatchInsideMarkdownLink(t *testing.T) {
	src := []byte("see [click](https://example.com) here")
	got := urlExp.ReplaceAll(src, []byte("$1[$2]($2)"))
	if string(got) != string(src) {
		t.Errorf("urlExp incorrectly modified existing markdown link.\n got: %q\nwant: %q",
			got, src)
	}
}

// TestURLExpMatchesBareURL exercises a documented use of urlExp: matching
// a bare URL preceded by whitespace and surrounding it with markdown link
// syntax.
func TestURLExpMatchesBareURL(t *testing.T) {
	src := []byte("go to https://example.com now")
	got := urlExp.ReplaceAll(src, []byte("$1[$2]($2)"))
	want := "go to [https://example.com](https://example.com) now"
	if string(got) != want {
		t.Errorf("urlExp replacement.\n got: %q\nwant: %q", got, want)
	}
}
