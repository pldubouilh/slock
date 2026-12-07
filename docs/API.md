# slock API contract

Single source of truth for the server and the client. If you need to change
something here, change it here first.

- All request and response bodies are JSON unless stated otherwise.
- Auth is a cookie: `slock_session`, `HttpOnly`, `SameSite=Lax`, `Path=/`.
- Errors: non-2xx with `{"error": "<code>", "message": "<human text>"}`.
  Codes: `unauthorized`, `forbidden`, `not_found`, `bad_request`, `conflict`,
  `too_large`, `invalid_credentials`, `account_disabled`, `internal`.
- IDs are JSON numbers (int64). Timestamps are RFC3339 strings.

## Object shapes

```jsonc
// User — `email` present only in /api/auth/me and admin endpoints.
// `avatar_url` is "" when the user has no picture; render initials on
// `avatar_color` instead. The URL carries a content hash, so it changes on
// every upload and may be cached forever.
{ "id": 3, "email": "ana@x.com", "display_name": "Ana", "avatar_color": 4,
  "status_text": "", "is_admin": false, "is_active": true,
  "created_at": "...", "last_seen_at": "...",
  "avatar_url": "/api/users/3/avatar?v=1a2b3c4d5e6f" }

// Channel — `kind` is "channel", "dm" or "note" (a shared note, see Notes).
{ "id": 12, "kind": "channel", "name": "design", "topic": "pixels",
  "is_private": false, "created_by": 1, "created_at": "...",
  "last_message_at": "...", "is_member": true, "muted": false,
  "unread_count": 3, "member_count": 8,   // unread_count saturates at 100
  "peer_user_id": 7,       // DMs only
  "members": [1,2,7] }     // only on GET /api/channels/{id}

// Message
{ "id": 901, "channel_id": 12, "user_id": 3, "body": "hi",
  "created_at": "...", "edited_at": null, "deleted_at": null,
  "attachments": [Attachment], "reactions": [Reaction],
  "client_id": "c-17",     // echoed from the send request, for optimistic UI
  "kind": "system" }       // omitted for normal messages; "system" = a channel
                           // -lifecycle note (created / renamed / made public
                           // or private / someone joined). user_id is who did
                           // it, body the predicate ("joined the channel").
                           // Ambient: never counts as unread, never web-pushed,
                           // excluded from search. Rendered as a centred line.

// Attachment
{ "id": 55, "message_id": 901, "uploader_id": 3, "filename": "shot.png",
  "mime": "image/png", "size_bytes": 91234, "is_image": true,
  "width": 1920, "height": 1080, "has_display": true, "has_thumb": true }

// Reaction (aggregated per emoji)
{ "emoji": "👍", "count": 2, "user_ids": [1,3], "mine": true }
```

Attachment URLs are built client-side:
`/api/files/{attachment_id}/{variant}/{urlencoded filename}` where variant is
`original`, `display`, or `thumb`. Non-images only have `original`.

## Auth

| Method | Path | Body | Response |
|---|---|---|---|
| POST | `/api/auth/login` | `{email, password}` | `200 {user, must_change_pw}` + sets cookie |
| POST | `/api/auth/logout` | – | `204` |
| GET | `/api/auth/me` | – | `200 {user, must_change_pw, push_public_key}` |
| POST | `/api/auth/password` | `{current_password, new_password, display_name?}` | `204` |
| POST | `/api/auth/forgot` | `{email}` | `204` always (no account enumeration) |
| POST | `/api/auth/reset` | `{token, new_password}` | `204` |

Login failures return `401 invalid_credentials`. Deactivated users get
`403 account_disabled`. Passwords must be at least 8 characters.

## Version

`GET /api/version` → `200 {version: "2026-08-14-9f3c1ab"}` — **no auth**.

The build id is the commit date and short hash, so two builds of the same
commit report the same string. A working tree with uncommitted changes gets a
`-dirty` suffix. The same value rides on the SSE `hello` frame, which is how a
client notices it reconnected to a newer build and reloads itself.

## Workspace identity

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/api/workspace` | – | `200 {workspace: {name, icon_url}}` — **no auth** |
| GET | `/api/workspace/icon` | – | image bytes, or `404` when unset — **no auth** |
| PATCH | `/api/admin/workspace` | `{name}` | `200 {workspace}` |
| POST | `/api/admin/workspace/icon` | multipart, field `file` | `200 {workspace}` |
| DELETE | `/api/admin/workspace/icon` | – | `200 {workspace}` |

The name and the mark beside it are admin-editable. `GET` is unauthenticated so
the sign-in page can brand itself. Name is 1–40 characters, defaulting to
`slock`. The icon takes the same image types as an avatar, 4 MB max, and
`icon_url` is `""` when unset — clients fall back to the built-in SVG mark.
Writes broadcast `workspace.update`.

## Users

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/api/users` | – | `200 {users: [User]}` — all active users |
| PATCH | `/api/users/me` | `{display_name?, avatar_color?, status_text?}` | `200 {user}` |
| POST | `/api/users/me/avatar` | multipart, field `file` | `200 {user}` |
| DELETE | `/api/users/me/avatar` | – | `200 {user}` |
| GET | `/api/users/{id}/avatar` | – | image bytes, or `404` if unset |

Profile pictures: JPEG/PNG/GIF/WebP only, 8 MB max, recompressed and downscaled
to 480px on the long edge on upload. Anything else is `400`, oversize is `413`.
Uploading replaces the previous picture; `DELETE` reverts to initials. Both
write endpoints broadcast `user.update` so other clients re-render immediately.
`GET` is readable by any signed-in user and is served `immutable`, which is safe
because the URL is versioned by content hash.

## Channels & DMs

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/api/channels` | – | `200 {channels: [Channel], dms: [Channel], notes: [Channel]}` |
| POST | `/api/channels` | `{name, topic?, is_private?}` | `201 {channel}` |
| GET | `/api/channels/{id}` | – | `200 {channel}` (includes `members`) |
| PATCH | `/api/channels/{id}` | `{name?, topic?, is_private?}` | `200 {channel}` |
| DELETE | `/api/channels/{id}` | `{name}` — the channel's name, to confirm | `204` |
| POST | `/api/channels/{id}/join` | – | `200 {channel}` |
| POST | `/api/channels/{id}/leave` | – | `204` |
| POST | `/api/channels/{id}/members` | `{user_id}` | `204` |
| DELETE | `/api/channels/{id}/members/{userID}` | – | `204` |
| POST | `/api/channels/{id}/read` | `{last_message_id}` | `204` |
| POST | `/api/channels/{id}/mute` | `{muted}` | `204` — per-member, suppresses push |
| POST | `/api/channels/{id}/typing` | – | `204` |
| POST | `/api/dms` | `{user_id}` | `200 {channel}` — get-or-create |

`unread_count` is capped at 100: counting exactly would mean scanning all
history on every call, so the server stops there and clients render anything at
the cap as "99+". The same cap applies to the push badge total.

PATCH (and member removal) is admin, or creator while they can still read the channel — a creator removed from their private channel can't flip it public to get back in. `is_private` may be toggled after creation: making a channel private drops it for non-members, making it public exposes it to everyone (allowlist permitting). A privacy change or a rename changes per-viewer visibility (allowlists are by name) in ways one broadcast frame can't express, so both emit `channels.resync` to all clients (they refetch `/api/channels`) alongside a `channel.update` to members; a rename also drops members whose allowlist doesn't cover the new name. Topic-only edits emit `channel.update` with just the shared fields (`id, kind, name, topic, is_private`), to members for a private channel and to allowlist-permitted users for a public one; clients ignore updates for channels they don't know.

DELETE removes a named channel for good, with the same permission as PATCH (admin, or creator while they can still read it). The body must repeat the channel's name (case-insensitive, a leading `#` is fine), or it's `400`; the web client asks twice and then makes you type it. Messages, pins, reactions, memberships and queued pushes cascade; each attached file is removed from storage once no other attachment, avatar or workspace icon uses the same bytes (the store is content-addressed). It emits `channel.delete` to the members of a private channel, or to every allowlist-permitted user for a public one. DMs can't be deleted (`403`).

`GET /api/channels` returns **all** public channels (so the browser/Ctrl-K can
list ones you have not joined) plus private channels you belong to. `dms` holds
only DM channels you belong to that have at least one message or were opened by
you.

`POST /api/dms` with your own `user_id` gets-or-creates your self-DM (one member, `peer_user_id` = you). It used to be the client's **Notes**; migration 0013 copied its text into each person's Personal note (see Notes), and the web client no longer lists it. It never notifies or counts as unread, since push and unread both skip the message's own author.

Channel names: lowercase, 1–40 chars, `[a-z0-9-_]`, unique. The server
normalises (lowercases, spaces → `-`). Duplicate name → `409 conflict`.

Only the creator or an admin may rename/retopic a channel or remove members.
DM channels cannot be renamed, joined, or left.

## Notes

A note is a channel of `kind: "note"` holding one plain text instead of messages, edited by several people at once. The channel routes above manage it: PATCH renames it (`name` is a free-text title, 1–80 characters, not unique; `topic` is ignored) or flips `is_private`, `/join`, `/leave`, `/members` and DELETE (body `{name}` = the title) work as for a channel, with the same permissions. It never has messages (`POST /messages` → `400`), activity lines, unread counts or push.

Notes start private. A private note belongs to its members alone, like a DM: a workspace admin who is not its creator cannot rename it, make it public, add or remove people, or delete it (`403`), and adding people to it takes membership even for an admin; public notes stay manageable by admins like channels. A public note is listed for, and readable and editable by, everyone not limited to a channel allowlist; a limited user only sees the notes they are a member of (invites are never checked against the allowlist, which names channels). `GET /api/channels` returns them in `notes`: the ones you are in plus the public ones, sorted by title, each with `note_rev` (the text's current revision; left out at 0). The client keeps every listed note in the service worker's API store for offline reading and refetches only those whose stored revision is behind `note_rev`; the service worker answers `GET /api/notes/{id}` from that store first, as it does the other reads it keeps, and fetches the live copy behind it.

Every account has a private **Personal note**, made with the account; migration 0013 made one for each existing account, filled with what they had written in their self-DM ("Notes"): oldest first, one message per paragraph, attachments named in brackets.

| Method | Path | Body | Response |
|---|---|---|---|
| POST | `/api/notes` | `{name, is_private?}` — private unless `is_private: false` | `201 {channel}` |
| GET | `/api/notes/{id}` | – | `200 {note: {channel_id, body, rev, updated_at, updated_by}}` |
| POST | `/api/notes/{id}/ops` | `{base_rev, client_op, op}` | `200 {rev}` |
| GET | `/api/notes/{id}/ops?since=REV` | – | `200 {rev, ops: [NoteOp]}`, oldest first; `409` once pruned |
| POST | `/api/notes/{id}/caret` | `{rev, start, end}` — your caret/selection; `start: -1` = you left | `204` |

Editing is operational transformation. `rev` counts the edits applied to the text. An edit `op` is the ot.js array form walking the whole text: a positive number keeps that many characters, a negative number deletes that many, a string inserts itself, e.g. `[5, "hi", -3, 10]`. Lengths count UTF-16 code units (JS string lengths), and the op's kept + deleted total must equal the text's length at `base_rev`, the revision the client last had. The server rebases the edit over every edit applied since `base_rev` (where two edits insert at the same spot, the incoming one goes first), applies it, and answers with its new `rev`. `client_op` is the sender's id for the edit: a retried send of an edit already applied answers with its revision and changes nothing. Editing a public note you are not in joins you. Texts are capped at 500,000 units.

Carets: a client posts where its caret (or selection) is, throttled and again every 25 s while the note stays open, in UTF-16 positions of the text at revision `rev` (its own unconfirmed edits taken out). Nothing is stored; the server relays it to the other members as `note.caret` `{channel_id, user_id, rev, start, end}`. Receivers shift it through the edits applied since `rev`, and drop a caret not heard from for 70 s.

Every applied edit goes to the note's members as a `note.op` frame (`NoteOp`: `{channel_id, rev, user_id, client_op, op}`), in revision order, the sender included: the client recognises its own edit by `client_op` as the acknowledgement. A client that sees a gap in the revisions fetches the missing edits with `GET /ops?since=`. The server keeps the last 1,000 edits of each note; a client further behind than that gets `409` and reloads the note.

## Messages

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/api/channels/{id}/messages?before=&after=&limit=` | – | `200 {messages: [Message], has_more}` |
| POST | `/api/channels/{id}/messages` | `{body, attachment_ids?: [], client_id?}` | `201 {message}` |
| PATCH | `/api/messages/{id}` | `{body}` | `200 {message}` |
| DELETE | `/api/messages/{id}` | – | `204` (soft delete) |
| PUT | `/api/messages/{id}/reactions/{emoji}` | – | `204` |
| DELETE | `/api/messages/{id}/reactions/{emoji}` | – | `204` |
| PUT | `/api/messages/{id}/pin` | – | `204` |
| DELETE | `/api/messages/{id}/pin` | – | `204` |
| GET | `/api/channels/{id}/pins` | `?limit=` (default 50, max 200) | `200 {pins: [Message + pinned_by, pinned_at]}` |

A pin belongs to the channel rather than to the person who placed it: pinning
is recorded once per message, anyone who may read the channel may pin or unpin
(the same rule as reactions), and a soft-deleted message is refused and drops
out of the listing. Messages carry `pinned` in every response, hydrated with
attachments and reactions in the same batch.

- `limit` defaults to 50, max 200. Messages come back **oldest → newest**.
- `before=<id>` returns messages older than that id (scroll-back);
  `after=<id>` returns newer ones (gap-fill after reconnect).
- `around=<id>` returns a window centred on that message: up to `limit/2` at or before it and up to `limit/2` after, oldest first, with `has_more` (older exist) and `has_more_after` (newer exist). The client uses it to jump to a far-back message (search, links, Latest) without paging through everything in between, then pages with `before`/`after` as you scroll. The service worker never caches `before`, `after` or `around` responses; only a channel's newest page is kept for offline reading.
- The web client keeps a bounded window in the page: back at the bottom (after the scroll settles), and when (re)opening a channel, it trims to the newest 150 messages; scrolling up re-fetches the rest.
- A message needs a non-empty `body` **or** at least one attachment.
- `client_id` is an idempotency key: `(user_id, client_id)` is unique, so a
  retried POST (a browser re-sending over a flaky connection, or a manual
  retry) returns the original message — `200` with the existing one, no
  duplicate insert or re-publish — rather than a second `201`. An empty/absent
  `client_id` is never deduped.
- The web client leans on that for its device-local **outbox** (`slock:outbox` in localStorage): every message is stored there before it's sent and removed only once the server confirms it. After a reload or crash, unconfirmed messages reappear as "not sent" and go out on the next connection; network and 5xx failures retry by themselves (on reconnect and every 20 s while connected), while 4xx refusals wait for the user's Retry or Discard. Drafts are saved on every pause in typing and whenever the app goes to the background. Nothing is ever stored server-side until it's actually sent.
- Body max 40,000 characters (Unicode code points). The client folds anything over 10,000 behind a "Show more" button, and refuses an over-long send up front with a count instead of letting it fail. Drafts are never truncated. Only the author may edit; author or admin may delete.
- **`[more]` folds.** Lines between a `[more]` line and a `[/more]` line are folded behind a "Show more" button in the client (a second `[more]` also closes one; one left open runs to the end; inside ``` fences the markers are plain text). The body is stored as written; web push notifications show each folded part as "…".
- **`wrap` fences.** A ``` fence whose content starts with `wrap` (then a newline, or a space and the code on the same line) is shown by the client folded to five lines (a click unfolds it, up to the height of the visible message pane, scrolling inside past that), with a copy button that copies the code without the fence or the `wrap` word. The body is stored as written.
- Soft-deleted messages come back with `deleted_at` set and `body: ""`.
- `{emoji}` is URL-encoded; server caps it at 24 bytes.
- Posting a message joins the sender to a public channel automatically.
- **@-mentions invite.** In a named channel (public or private), a new message that @-mentions an active person who is not a member adds them, in the same transaction, so they receive the message live and get pushed like any member. Mentions are matched by display name with the client's rules (the `@` starts the text or follows whitespace or `([{'">`, longest name wins, case-insensitive, ends at a word boundary; inline code and fences don't count). Bots, deactivated accounts and limited users outside their allowlist are skipped. Each invitee gets `channel.new` (its unread count leaves the mention to the `message.new` that follows), everyone gets `channel.members`, and a system note "<invitee> was added by <sender>" lands after the message. The invitee's read marker sits just before the mention, so only that (not the channel's history) shows as unread. Edits and bot posts never invite. DMs are unaffected.

## Files

| Method | Path | Body | Response |
|---|---|---|---|
| POST | `/api/uploads` | multipart, field `file` | `201 {attachment}` |
| GET | `/api/channels/{id}/attachments` | `?before=<attachment id>&limit=` | `200 {attachments, has_more}` |
| GET | `/api/files/{id}/{variant}/{filename}` | – | file bytes |

Uploads are not attached to a message until one references the id. Only the
uploader may reference an unattached attachment. Downloads require the caller
to be able to read the message's channel. Non-image downloads are served
`Content-Disposition: attachment`.

`/api/channels/{id}/attachments` pages a channel's attachments newest first
(deleted messages excluded), with the same read access as message history.
Each element is an Attachment plus `user_id` and `created_at` from its message.

## Search

`GET /api/search?q=<query>&limit=<n>` → `200 {results: [SearchResult], notes: [NoteHit]}`

```jsonc
{ "message": Message, "channel_id": 12, "channel_name": "design",
  "channel_kind": "channel", "user_id": 3, "user_name": "Ana",
  "snippet": "…a <mark>pixel</mark> perfect…" }
```

`notes` are the notes you can open (yours, or public ones unless you are limited to an allowlist) whose text contains every word of the query, case- and accent-insensitive substring match, most recently edited first, at most 5. A query with `from:` or `in:` returns none. `at` / `len` locate the first match in UTF-16 units, as the editor counts, so the client opens the note with it selected:

```jsonc
{ "channel_id": 40, "name": "Groceries", "updated_at": "2026-10-20T09:12:00Z",
  "snippet": "Buy <mark>milk</mark> and eggs…", "at": 15, "len": 4 }
```

Query grammar — filters may appear anywhere, remaining words are the text:

- `from:@ana` or `from:ana` — messages by that display name (case-insensitive).
- `in:#design` or `in:design` — messages in that channel.
- `filetype:pdf` (or `filetype:.pdf`, any case) — messages with a file of that extension. Other words are then looked for in the names of those files only (every word in one file's name, case- and accent-insensitive substring), never in the text; with no words, every such message. Its `snippet` leads with `📎 ` and that file's name, matches marked, then ` — ` and the start of the text if there is any. No `notes` come back.
- Everything else is full-text (Postgres `websearch_to_tsquery`), with every
  word also matched by prefix (`anthropi` finds "anthropic") — the tsvector
  stores unstemmed `simple` lexemes alongside the stemmed `english` ones so
  partially-typed words land. URLs, emails and other dotted/slashed strings are
  also indexed by their parts, so `research` finds a message containing
  `www.research.example.co.uk`. Quoted phrases, `or` and `-negation` keep their
  websearch meaning.
- A message also matches when one of its files' names contains every word of the text (case-insensitive substring, quotes dropped, as for notes). When only the file name matched, its `snippet` leads with `📎 ` and that name, matches marked, then ` — ` and the start of the text if there is any.
- Diacritics never matter, in messages, notes and file names alike: `lea` finds "Léa" and `Léa` finds "Lea". Messages are indexed and queried through the `slock_english` / `slock_simple` text search configurations (migration 0014: the `unaccent` dictionary in front of `english` / `simple`, which needs the `unaccent` extension, shipped with the postgres images), so snippets still mark the word as written. Notes and file names compare `unaccent()`ed text.

Results are limited to channels the caller can read, newest first, default
limit 30 (max 100). `snippet` is server-rendered with `ts_headline`; it is
**pre-escaped HTML** where only `<mark>` tags appear — the client may insert it
with `innerHTML` after verifying nothing else is present, or render it as text.
Text-free searches (only filters) are allowed and return the latest messages
matching the filters.

## Latest

| Method | Path | Query | Response |
|---|---|---|---|
| GET | `/api/latest` | `limit?` (default 50, max 100), `before?` (message id), `dms?`, `only?` | `200 {messages: [Message], has_more}` |

Backs the client's "Latest" meta-channel: the newest messages across every channel and DM the caller is a **member** of, oldest first within the page (like channel history), paged backwards with `before`. Deleted messages and system notes are left out, and the allowlist and history cutoff apply as everywhere else.

- `dms=0` leaves DMs out; by default they're included.
- `only=1,2,3` restricts named channels to those ids (the client sends its pinned channels when "Pinned channels only" is on). DMs are governed by `dms` alone. An empty `only=` means no named channels.

Latest is purely a view: it has no unread count, doesn't mark anything read, and triggers no notifications. Its two toggles are device-local (`localStorage`), like pinning.

## Realtime

`GET /api/events` — Server-Sent Events. Each frame is
`event: <type>` + `data: <json>`. A comment heartbeat (`: ping`) is sent every
25 seconds. The client reconnects with backoff and then gap-fills each open
channel with `after=<last known id>`.

| Event | Data |
|---|---|
| `hello` | `{user_id, client_id, online: [id], server_time, version}` — first frame; `client_id` names this stream for `/api/events/visible` |
| `message.new` | `{message: Message, channel: {id, kind, name}, user: {id, display_name}}` |
| `message.update` | `{message: Message}` |
| `message.delete` | `{message_id, channel_id}` |
| `reaction` | `{message_id, channel_id, reactions: [Reaction]}` |
| `pin` | `{message_id, channel_id, pinned}` — a message was pinned or unpinned |
| `channel.new` | `{channel: Channel}` — you were added, or a public channel was created |
| `channel.update` | `{channel: Channel}` |
| `channel.delete` | `{channel_id}` — the channel was deleted; clients drop it (and move off it if open) |
| `note.op` | `NoteOp` `{channel_id, rev, user_id, client_op, op}` — an edit applied to a note you are in (see Notes) |
| `note.caret` | `{channel_id, user_id, rev, start, end}` — someone's caret in a note you are in; `start: -1` = they left it |
| `channel.members` | `{channel_id, members: [id], member_count}` |
| `channel.read` | `{channel_id, last_read_message_id}` — from your other tabs |
| `channel.mute` | `{channel_id, muted}` — from your other tabs |
| `channels.resync` | `{}` — your channel allowlist changed; refetch `/api/channels` |
| `workspace.update` | `{workspace: {name, icon_url}}` — admin changed the branding |
| `typing` | `{channel_id, user_id}` |
| `presence` | `{user_id, online: bool}` |
| `user.update` | `{user: User}` — profile changed (name, colour, status) |

`message.new` goes to every member of the channel, including the sender (the
sender dedupes on `client_id`). Non-members of a public channel do not receive
its message events; they see the channel in the browser and get history when
they open it.

Each stream also carries a tab-visibility flag, used only to decide whether to
send web push (a hidden tab keeps its stream open but should not silence
notifications). The state at connect time comes from `GET /api/events?visible=0|1`
(default visible); later changes are reported with
`POST /api/events/visible {client_id, visible}` → `204`, where `client_id` is
the value from that stream's `hello` frame. A stale `client_id` is accepted
silently.

## Web push

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/api/push/key` | – | `200 {public_key}` (empty string if disabled) |
| POST | `/api/push/subscribe` | `{endpoint, keys: {p256dh, auth}}` | `204` |
| POST | `/api/push/unsubscribe` | `{endpoint}` | `204` |

A push is queued for a new message to each member who has **no visible tab**
(per the SSE visibility flag above — merely being connected does not count),
is not the author, and has not muted the channel. Queued pushes are rows in
`push_queue` (one per user+channel; a newer message replaces the row's
payload without extending its deadline) drained by a background worker, so
they survive restarts, retry with backoff on push-service failures, and are
safe with multiple server instances (`FOR UPDATE SKIP LOCKED`). A member who
is connected somewhere (hidden tab) gets a 5-minute grace period first:
reading the channel past the message on any device cancels the row, and the
worker re-checks read state, visibility, membership and message existence at
delivery — an edit is delivered with fresh text, a deletion delivers nothing.
Members with no connection at all are due immediately. Payload delivered to
the service
worker: `{title, body, tag, url, badge, channel_id}` where `url` is
`/?c=<channel_id>` and `badge` is that user's total unread count at send time, muted channels left out (as the client counts it).
Requests to the push service carry `Urgency: high` and `Topic: channel-<id>`,
so an unreachable device wakes to at most one queued notification per channel.
A push may still be delivered hours after it was sent and cannot be retracted,
so the service worker makes the final call: on delivery it fetches the channel
list, drops the notification if the channel (named channel, DM or note) has
been read meanwhile, and recomputes the app badge from the fresh unread counts
of all of them, muted ones left out (falling back to showing the notification
with the payload badge when the check fails).

## External send API

For scripts: no session, no JSON, one endpoint.

```sh
curl -H "Authorization: Bearer slk_..." -d 'the build is green' \
     https://slock.example.com/api/send/releases

curl -H "Authorization: Bearer slk_..." \
     'https://slock.example.com/api/send/@bob?msg=your%20build%20finished'
```

| Method | Path | Auth | Body |
|---|---|---|---|
| POST or GET | `/api/send/{target}` | `Authorization: Bearer <token>` or `X-Auth-Token` | the message |
| PUT | `/api/send/{message id}` | same | the new text |

- `{target}` is `channel`, `#channel` or `@user` (`#` optional; percent-encode
  it as `%23` if your tooling mangles it). `@user` matches a display name and
  opens the DM if it does not exist yet.
- The message is the **request body**, or `?msg=` if that is easier. Both are
  percent-decoded normally, so newlines and emoji work.
- Up to 40,000 characters per call, the same limit as the app. The raw body may be up to 512 KB, enough for a full-length message even when it's all emoji and form-encoded (`--data-urlencode`). For long text prefer the body (`-d @file.txt` or `--data-binary @file.txt`) over `?msg=`: very long URLs get cut by proxies and tools.
- Responses are plain text: `201` with `ok <message id>`, otherwise a 4xx with
  one line saying why.
- The token goes in a **header, never the URL** — query strings end up in proxy
  logs and browser history.
- Messages post as the token's own bot user, so they render with the token's
  name and appear in realtime, unread counts and push exactly like any other.

To amend a message, `PUT` the new text to the id the send answered with:

```sh
id=$(curl -s -H "Authorization: Bearer slk_..." -d 'deploying…' \
     https://slock.example.com/api/send/releases | cut -d' ' -f2)
curl -X PUT -H "Authorization: Bearer slk_..." -d 'deployed ✅' \
     https://slock.example.com/api/send/$id
```

- The text is read and limited exactly as for a send (body, form `msg=`, or `?msg=`). It replaces the whole message, which shows as edited, and open clients update live (`message.update`, as an edit in the app). An edit never notifies or changes unread counts.
- `200 ok <message id>`. A token can only edit its own bot's messages: anyone else's id answers `404`, as does one that doesn't exist. A deleted message answers `410`.
- The scope is checked again, so a token narrowed since it posted (or whose bot was removed from a private channel) gets `403` for that conversation.

Tokens are managed by admins:

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/api/admin/tokens` | – | `200 {tokens: [APIToken]}` |
| POST | `/api/admin/tokens` | `{name, scope}` | `201 {api_token, token}` — secret shown **once** |
| PATCH | `/api/admin/tokens/{id}` | `{name?, scope?, is_active?}` | `200 {api_token}` |
| DELETE | `/api/admin/tokens/{id}` | – | `204` |

```jsonc
// APIToken — the secret is never returned again after creation.
{ "id": 3, "name": "Deploy bot", "scope": "#eng, @bob, #releases",
  "is_active": true, "user_id": 12, "created_at": "...", "last_used_at": "..." }
```

`scope` is `*` for anywhere, or a comma/space separated list of `#channel` and
`@user` entries; a bare word is read as a channel. The server normalises it, so
`eng, @Bob` is stored as `#eng, @bob`. A channel entry never authorises the DM
of the same name, or vice versa. Only `sha256(token)` is stored.

Creating a token also creates the bot account it posts as (`is_bot`). Bots
cannot sign in, appear in `/api/users` so their name renders, and are excluded
from `/api/admin/users` because they are managed here instead. Deleting a token
leaves the bot and its messages: removing the user would erase history.

## Admin

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/api/admin/users` | – | `200 {users: [User]}` — includes inactive, with emails |
| POST | `/api/admin/users` | `{email, is_admin?, limit_history?, allowed_channels?}` | `201 {user, temp_password}` |
| PATCH | `/api/admin/users/{id}` | `{display_name?, is_admin?, is_active?, allowed_channels?}` | `200 {user}` |
| POST | `/api/admin/users/{id}/reset-password` | – | `200 {temp_password}` |

New users get a random temporary password returned **once** to the admin (the
plan is that the admin passes it on by hand) and `must_change_pw = true`.
Creation does **not** set a display name: the user chooses it on first login,
in the same forced flow that changes the password (`POST /api/auth/password`
accepts `display_name`, required while `must_change_pw`). Until then a
placeholder derived from the email stands in. If SendGrid is configured a
welcome mail is also attempted, best-effort. New users are auto-joined to
`#general` (unless their allowlist excludes it). Admins cannot deactivate or
demote themselves.

`limit_history: true` stamps `users.history_cutoff` with the account's creation time: that user never sees messages created before it — history pages (every `before`/`after` combination), search, pins, attachment lists, file downloads by id, reacting/pinning by message id, `message.update` realtime frames for edits of old messages, and unread counts all exclude them, server-side. The flag is set at creation only and never exposed on the wire;
clearing it later is a manual `UPDATE users SET history_cutoff = NULL`.

`allowed_channels` restricts a "limited" user to a set of channels: `*` (the
default) means no restriction, otherwise a comma-separated list of channel
names (stored lowercased, space-free). The user can only see, open, join, create, post to, search or receive realtime for named channels on the list — enforced server-side on the channel list, `requireMembership` (every read path), search, create, join, post (which would otherwise auto-join a public channel), add-member and channel announcements. DMs are never restricted. Editable any time via
PATCH; tightening it also drops the user's memberships in now-forbidden
channels. The value is exposed only to admins and to the user themselves;
`user.update` broadcasts to others omit it.
