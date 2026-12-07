package api

import (
	"strings"
	"testing"

	"slock/internal/db"
)

func TestParseSearchQuery(t *testing.T) {
	cases := []struct {
		in                    string
		text, from, inChannel string
	}{
		{"pixel perfect", "pixel perfect", "", ""},
		{"from:@ana in:#design pixel", "pixel", "ana", "design"},
		{"from:ana in:design", "", "ana", "design"},
		{"deploy FROM:Bob notes", "deploy notes", "Bob", ""},
		{"in:#general", "", "", "general"},
		{"  spaced   out  ", "spaced out", "", ""},
		{"from:", "", "", ""},
		{`from:"Ana Lee"`, "", "Ana Lee", ""},
		{`"pixel perfect" from:ana`, `"pixel perfect"`, "ana", ""},
		{"release in:#ops from:@ana", "release", "ana", "ops"},
		{"in:one in:two", "", "", "two"},
		{"filetype:pdf invoice", "invoice", "", ""},
	}
	for _, c := range cases {
		got := parseSearchQuery(c.in)
		if got.Text != c.text || got.From != c.from || got.Channel != c.inChannel {
			t.Errorf("parseSearchQuery(%q) = %+v, want text=%q from=%q in=%q",
				c.in, got, c.text, c.from, c.inChannel)
		}
	}
}

func TestPrefixTSQuery(t *testing.T) {
	cases := []struct{ in, want string }{
		{"anthropi", "anthropi:*"},
		{"pixel perfect", "pixel:* & perfect:*"},
		{`"quoted phrase"`, "quoted:* & phrase:*"},
		{"a & b | c:* !d", "a:* & b:* & c:* & d:*"},
		{"'; drop--", "drop:*"},
		{"&&& |||", ""},
		{"", ""},
		{"héllo wörld", "héllo:* & wörld:*"},
		// URLs / emails split into their parts so a piece like "research" matches.
		{"https://www.research.example.co.uk", "https:* & www:* & research:* & example:* & co:* & uk:*"},
		{"ana@example.com", "ana:* & example:* & com:*"},
	}
	for _, c := range cases {
		if got := prefixTSQuery(c.in); got != c.want {
			t.Errorf("prefixTSQuery(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSafeSnippet(t *testing.T) {
	in := `<script>alert(1)</script> a <mark>pixel</mark> & "more"`
	got := safeSnippet(in)
	if strings.Contains(got, "<script>") {
		t.Fatalf("snippet leaked a tag: %q", got)
	}
	if !strings.Contains(got, "<mark>pixel</mark>") {
		t.Fatalf("snippet lost its highlight: %q", got)
	}
	if !strings.Contains(got, "&amp;") {
		t.Fatalf("snippet did not escape ampersand: %q", got)
	}
}

func TestTruncateBody(t *testing.T) {
	if got := truncateBody("  hello   world "); got != "hello world" {
		t.Errorf("truncateBody = %q", got)
	}
	long := strings.Repeat("word ", 100)
	got := truncateBody(long)
	if len(got) > 210 {
		t.Errorf("truncateBody too long: %d", len(got))
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("truncateBody missing ellipsis: %q", got)
	}
}

func TestNoteSnippet(t *testing.T) {
	body := "Groceries\n\nBuy MILK and eggs 😀 then milk again"
	snip, at, n, ok := noteSnippet(body, []string{"milk", "eggs"})
	if !ok {
		t.Fatal("no match")
	}
	if want := "Groceries Buy <mark>MILK</mark> and <mark>eggs</mark> 😀 then <mark>milk</mark> again"; snip != want {
		t.Errorf("snippet = %q, want %q", snip, want)
	}
	if at != 15 || n != 4 {
		t.Errorf("at, len = %d, %d", at, n)
	}
	if _, _, _, ok := noteSnippet(body, []string{"milk", "bread"}); ok {
		t.Error("matched without every word")
	}
	if _, at, _, _ := noteSnippet("😀 x <b>", []string{"<b>"}); at != 5 {
		t.Errorf("utf-16 offset = %d, want 5", at)
	}
	if s, _, _, _ := noteSnippet("a <b> c", []string{"<b>"}); s != "a <mark>&lt;b&gt;</mark> c" {
		t.Errorf("not escaped: %q", s)
	}
	if likeEscape(`50%_\`) != `50\%\_\\` {
		t.Error("likeEscape")
	}
}

func TestFileSnippet(t *testing.T) {
	files := []db.Attachment{{Filename: "notes.txt"}, {Filename: "Q3 <Report>.pdf"}}
	words := []string{"report"}
	if got, want := fileSnippet(files, words, ""), "📎 Q3 &lt;<mark>Report</mark>&gt;.pdf"; got != want {
		t.Errorf("file only: got %q, want %q", got, want)
	}
	if got, want := fileSnippet(files, words, "see attached"), "📎 Q3 &lt;<mark>Report</mark>&gt;.pdf — see attached"; got != want {
		t.Errorf("with text: got %q, want %q", got, want)
	}
	if got, want := fileSnippet(files, words, "the <mark>report</mark>"), "the <mark>report</mark>"; got != want {
		t.Errorf("text hit: got %q, want %q", got, want)
	}
	if got, want := fileSnippet(files, []string{"budget"}, "hi"), "hi"; got != want {
		t.Errorf("no file hit: got %q, want %q", got, want)
	}
}

func TestSearchIgnoresDiacritics(t *testing.T) {
	if got := noteSearchWords(`Léa "ÇA"`); strings.Join(got, ",") != "lea,ca" {
		t.Errorf("noteSearchWords = %q", got)
	}
	// Either side may carry the accent; the mark covers the word as written.
	snip, at, n, ok := noteSnippet("Dîner avec Léa à Besançon", noteSearchWords("lea besancon"))
	if !ok {
		t.Fatal("no match")
	}
	if want := "Dîner avec <mark>Léa</mark> à <mark>Besançon</mark>"; snip != want {
		t.Errorf("snippet = %q, want %q", snip, want)
	}
	if at != 11 || n != 3 {
		t.Errorf("at, len = %d, %d", at, n)
	}
	if _, _, _, ok := noteSnippet("Lea", noteSearchWords("Léa")); !ok {
		t.Error("an accented query should match plain text")
	}
}

func TestFileTypeFilter(t *testing.T) {
	cases := []struct{ in, text, ft string }{
		{"filetype:pdf", "", "pdf"},
		{"invoice filetype:PDF", "invoice", "pdf"},
		{"filetype:.pdf march", "march", "pdf"},
		{"filetype:", "", ""},
	}
	for _, c := range cases {
		got := parseSearchQuery(c.in)
		if got.Text != c.text || got.FileType != c.ft {
			t.Errorf("parseSearchQuery(%q) = %+v, want text=%q filetype=%q", c.in, got, c.text, c.ft)
		}
	}

	files := []db.Attachment{{Filename: "photo.png"}, {Filename: "Facture mars.PDF"}, {Filename: "notes.pdf"}}
	if got := fileTypeSnippet(files, "pdf", nil, "here <it> is"); got != "📎 Facture mars.PDF — here &lt;it&gt; is" {
		t.Errorf("no words: %q", got)
	}
	if got := fileTypeSnippet(files, "pdf", noteSearchWords("notes"), ""); got != "📎 <mark>notes</mark>.pdf" {
		t.Errorf("with words: %q", got)
	}
	if hasExt("archive.pdf.zip", "pdf") || !hasExt("A.Pdf", "pdf") {
		t.Error("hasExt")
	}
}
