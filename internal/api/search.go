package api

import (
	"html"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"slock/internal/db"
	"slock/internal/httpx"
)

// searchQuery is a parsed `q`: the free-text part plus the from:/in: filters.
type searchQuery struct {
	Text     string
	From     string // display name, without the leading @
	Channel  string // channel name, without the leading #
	FileType string // file extension, lowercased, without the leading dot
}

// parseSearchQuery pulls `from:`, `in:` and `filetype:` filters out of the
// query wherever they appear; everything else is free text. A leading @ or # on the value is
// optional. The last occurrence of a filter wins.
func parseSearchQuery(q string) searchQuery {
	var out searchQuery
	var words []string
	for _, tok := range tokenizeQuery(q) {
		lower := strings.ToLower(tok)
		switch {
		case strings.HasPrefix(lower, "from:"):
			if v := cleanFilterValue(tok[len("from:"):]); v != "" {
				out.From = v
			}
		case strings.HasPrefix(lower, "in:"):
			if v := cleanFilterValue(tok[len("in:"):]); v != "" {
				out.Channel = v
			}
		case strings.HasPrefix(lower, "filetype:"):
			v := strings.ToLower(cleanFilterValue(tok[len("filetype:"):]))
			if v = strings.TrimLeft(v, "."); v != "" {
				out.FileType = v
			}
		default:
			words = append(words, tok)
		}
	}
	out.Text = strings.Join(words, " ")
	return out
}

// tokenizeQuery splits on whitespace but keeps a double-quoted run together so
// `from:"Ana Lee"` stays one token. Quotes are left on free-text tokens:
// websearch_to_tsquery reads them as a phrase.
func tokenizeQuery(q string) []string {
	var out []string
	var cur strings.Builder
	inQuote := false
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range q {
		switch {
		case r == '"':
			inQuote = !inQuote
			cur.WriteRune(r)
		case unicode.IsSpace(r) && !inQuote:
			flush()
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return out
}

// cleanFilterValue strips the sigil and any wrapping quotes from a filter value.
func cleanFilterValue(v string) string {
	v = strings.Trim(v, `"'`)
	v = strings.TrimPrefix(v, "@")
	v = strings.TrimPrefix(v, "#")
	return strings.TrimSpace(v)
}

// prefixTSQuery renders the free text as a to_tsquery input where every word
// matches by prefix (`anthropi:*` finds "anthropic"). Splitting on any
// non-alphanumeric run (not just whitespace) breaks dotted/slashed strings —
// URLs, emails, identifiers — into their parts, so "research" or the whole
// "www.research.example.co.uk" both match. Nothing the tsquery parser cares about
// survives; phrases/or/negation are the websearch arm's job.
func prefixTSQuery(text string) string {
	const maxTerms = 8
	notWord := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	var terms []string
	for _, w := range strings.FieldsFunc(text, notWord) {
		terms = append(terms, w+":*")
		if len(terms) == maxTerms {
			break
		}
	}
	return strings.Join(terms, " & ")
}

// headlineOptions keeps the snippet to a single short fragment.
const headlineOptions = "StartSel=<mark>,StopSel=</mark>,MaxFragments=1,MaxWords=18,MinWords=5"

// safeSnippet makes a ts_headline result safe to hand to innerHTML: escape the
// whole string, then bring back only the <mark> tags we asked Postgres for.
// ts_headline does not escape the body, so this has to happen in Go.
func safeSnippet(headline string) string {
	escaped := html.EscapeString(headline)
	escaped = strings.ReplaceAll(escaped, "&lt;mark&gt;", "<mark>")
	escaped = strings.ReplaceAll(escaped, "&lt;/mark&gt;", "</mark>")
	return escaped
}

// fileSnippet leads a result's snippet with the first of its files named with
// every word, matches marked, when the text itself had nothing to mark (the
// message was found by its file's name).
func fileSnippet(files []db.Attachment, words []string, snippet string) string {
	if strings.Contains(snippet, "<mark>") {
		return snippet
	}
	for _, f := range files {
		if name, _, _, ok := noteSnippet(f.Filename, words); ok {
			if strings.TrimSpace(snippet) == "" {
				return "📎 " + name
			}
			return "📎 " + name + " — " + snippet
		}
	}
	return snippet
}

// fileTypeSnippet leads a filetype: result with its first file of that type
// (named with every word, when there are words), matches marked, then the
// start of the text if there is any. The text itself was not searched.
func fileTypeSnippet(files []db.Attachment, ext string, words []string, body string) string {
	name := ""
	for _, f := range files {
		if !hasExt(f.Filename, ext) {
			continue
		}
		if len(words) == 0 {
			name = html.EscapeString(f.Filename)
			break
		}
		if marked, _, _, ok := noteSnippet(f.Filename, words); ok {
			name = marked
			break
		}
	}
	text := html.EscapeString(truncateBody(body))
	switch {
	case name == "":
		return text
	case strings.TrimSpace(text) == "":
		return "📎 " + name
	default:
		return "📎 " + name + " — " + text
	}
}

// hasExt says whether filename ends in .ext (ext lowercased, no dot).
func hasExt(filename, ext string) bool {
	return strings.HasSuffix(strings.ToLower(filename), "."+ext)
}

// truncateBody shortens a plain body used as a snippet when there is no text
// query to highlight.
func truncateBody(body string) string {
	const max = 200
	body = strings.Join(strings.Fields(body), " ")
	if len(body) <= max {
		return body
	}
	cut := body[:max]
	if i := strings.LastIndexByte(cut, ' '); i > max/2 {
		cut = cut[:i]
	}
	return cut + "…"
}

// handleSearch parses from:/in: filters plus free text and runs a full-text
// query scoped to channels the caller may read. See docs/API.md § Search.
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) error {
	me := currentUser(r)
	q := parseSearchQuery(r.URL.Query().Get("q"))
	limit := httpx.Clamp(httpx.QueryInt(r, "limit", 30), 1, 100)

	if q.Text == "" && q.From == "" && q.Channel == "" && q.FileType == "" {
		httpx.JSON(w, http.StatusOK, map[string]any{"results": []db.SearchResult{}, "notes": []noteHit{}})
		return nil
	}

	// Placeholders are built programmatically; no user input is ever pasted
	// into the SQL text.
	args := []any{me.ID}
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}

	var where []string
	where = append(where, "m.deleted_at IS NULL")
	where = append(where, "m.kind = 'user'") // system notes are not search hits
	where = append(where, `(c.kind = 'channel' AND NOT c.is_private
	                        OR EXISTS (SELECT 1 FROM channel_members cm
	                                    WHERE cm.channel_id = m.channel_id AND cm.user_id = $1))`)
	// Per-user limited history: a viewer with users.history_cutoff set never
	// sees messages older than their account, search included.
	where = append(where,
		`m.created_at >= COALESCE((SELECT history_cutoff FROM users WHERE id = $1), '-infinity'::timestamptz)`)
	// Per-user channel allowlist: a "limited" user never matches messages in a
	// channel outside its list. DMs are never restricted.
	if allowAll, allowed := me.AllowedChannelsSQL(); !allowAll {
		where = append(where, "(c.kind = 'dm' OR c.name = ANY("+arg(allowed)+"::text[]))")
	}

	snippet := "left(m.body, 400)"
	if q.FileType != "" {
		// Files of that type: the words are looked for in the file names only
		// (all of them, in one file), never in the text. No words: every
		// message with such a file, newest first like any search.
		conds := []string{"a.message_id = m.id",
			"lower(a.filename) LIKE " + arg("%."+likeEscape(q.FileType))}
		for _, w := range noteSearchWords(q.Text) {
			conds = append(conds, "unaccent(a.filename) ILIKE "+arg("%"+likeEscape(w)+"%"))
		}
		where = append(where, "EXISTS (SELECT 1 FROM attachments a WHERE "+strings.Join(conds, " AND ")+")")
	} else if q.Text != "" {
		p := arg(q.Text)
		// websearch keeps phrases/or/negation working; the OR'd prefix arm
		// makes partially-typed words match ("anthropi" finds "anthropic").
		// The prefix arm uses the simple config on both sides: the tsvector
		// stores unstemmed lexemes alongside the english ones (0004), and
		// stemming the query here would shorten the very prefix being typed.
		// The slock_* configurations fold diacritics on both sides (0014):
		// "lea" finds "Léa", and the headline still marks "Léa".
		tsq := "websearch_to_tsquery('slock_english', " + p + ")"
		if pre := prefixTSQuery(q.Text); pre != "" {
			tsq = "(" + tsq + " || to_tsquery('slock_simple', " + arg(pre) + "))"
		}
		// A message also matches when one of its files is named with every
		// word (substring, as for notes). The union keeps the GIN index on the
		// text arm; attachments is scanned for the names.
		hit := "SELECT id FROM messages WHERE search_tsv @@ " + tsq
		if words := noteSearchWords(q.Text); len(words) > 0 {
			var conds []string
			for _, w := range words {
				conds = append(conds, "unaccent(a.filename) ILIKE "+arg("%"+likeEscape(w)+"%"))
			}
			hit += " UNION SELECT a.message_id FROM attachments a WHERE a.message_id IS NOT NULL AND " +
				strings.Join(conds, " AND ")
		}
		where = append(where, "m.id IN ("+hit+")")
		snippet = "ts_headline('slock_english', m.body, " + tsq + ", " + arg(headlineOptions) + ")"
	}
	if q.From != "" {
		where = append(where, "lower(u.display_name) = lower("+arg(q.From)+")")
	}
	if q.Channel != "" {
		where = append(where, "lower(c.name) = lower("+arg(q.Channel)+")")
	}

	sql := `SELECT ` + messageCols + `, c.name, c.kind, u.display_name, ` + snippet + `
	          FROM messages m
	          JOIN channels c ON c.id = m.channel_id
	          JOIN users u ON u.id = m.user_id
	         WHERE ` + strings.Join(where, " AND ") + `
	         ORDER BY m.id DESC LIMIT ` + arg(limit)

	rows, err := s.DB.Pool.Query(r.Context(), sql, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	results := []db.SearchResult{}
	msgs := []db.Message{}
	for rows.Next() {
		var (
			m   db.Message
			res db.SearchResult
			raw string
		)
		if err := rows.Scan(&m.ID, &m.ChannelID, &m.UserID, &m.Body, &m.CreatedAt, &m.EditedAt,
			&m.DeletedAt, &m.Kind, &res.ChannelName, &res.ChannelKind, &res.UserName, &raw); err != nil {
			return err
		}
		m.Kind = "" // results are all kind='user' (filtered); keep it off the wire
		m.Attachments = []db.Attachment{}
		m.Reactions = []db.Reaction{}
		res.ChannelID = m.ChannelID
		res.UserID = m.UserID
		switch {
		case q.FileType != "":
			// Built from the files once they are loaded, below.
		case q.Text != "":
			res.Snippet = safeSnippet(raw)
		default:
			res.Snippet = html.EscapeString(truncateBody(raw))
		}
		msgs = append(msgs, m)
		results = append(results, res)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if err := s.hydrate(r.Context(), msgs, me.ID); err != nil {
		return err
	}
	words := noteSearchWords(q.Text)
	for i := range results {
		results[i].Message = msgs[i]
		switch {
		case q.FileType != "":
			results[i].Snippet = fileTypeSnippet(msgs[i].Attachments, q.FileType, words, msgs[i].Body)
		case q.Text != "":
			results[i].Snippet = fileSnippet(msgs[i].Attachments, words, results[i].Snippet)
		}
	}

	// Notes have no author, messages or files, so from:, in: and filetype:
	// leave them out.
	notes := []noteHit{}
	if q.From == "" && q.Channel == "" && q.FileType == "" {
		if notes, err = s.searchNotes(r.Context(), me, noteSearchWords(q.Text)); err != nil {
			return err
		}
	}

	httpx.JSON(w, http.StatusOK, map[string]any{"results": results, "notes": notes})
	return nil
}
