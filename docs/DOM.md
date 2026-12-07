# slock client contract

`web/assets/` is split between two authors, so the seam between markup and
behaviour is written down here.

- **`index.html`, `login.html`, `reset.html`, `style.css`, `manifest.webmanifest`, `icons/`**
  own the structure and all visual design.
- **`app.js`, `sw.js`** own behaviour. `app.js` never writes CSS values; it
  toggles the classes and attributes listed below.

Plain HTML/CSS/JS. No framework, no build step, no bundler, no external fonts
or CDN requests — a strict same-origin CSP is enforced by the server. `app.js`
is loaded as `<script type="module" src="/app.js"></script>`.

## Rule of thumb

Every id below must exist in the markup with that exact id. Anything else —
extra wrappers, decorative elements, class names, the entire look — is the
markup author's call. JS clones `<template>` elements rather than writing HTML
strings, so the templates are where message/row structure lives.

## Page shell (`index.html`)

```
#app                        layout root
  #sidebar                  the channel/DM pane
    #workspace-name         the workspace name, admin-editable
    #workspace-icon         <img> for the admin-set icon, JS toggles [hidden]
    .workspace-logo         the built-in SVG mark, shown when there is no icon
    #search-trigger         icon button beside the workspace name — opens the
                        palette (magnifier + "⌘K" hint)
    (channel rows)          a public channel you have not joined is left out of
                        #channel-list unless Profile → Display → "Unjoined
                        channels" is on (localStorage["slock:show-unjoined"],
                        default hide), it is pinned, open, or has an unread
                        mention; ⌘K still lists it ("Not joined · …")
    #fold-channels          .fold-btn (pin icon) in the Channels section head,
                        beside #new-channel-btn — folds that section to "pinned
                        only" (localStorage["slock:fold-channels"]); .is-on
                        (accent) when folded. [hidden] until a channel in the
                        section is pinned (kept while folded, to undo it)
    #group-channels         .fold-btn (chevron) beside it — folds unpinned
                        channels sharing a name prefix ("bd-blabla", "bd-bob")
                        into one #tpl-channel-group "bd-*" row
                        (localStorage["slock:group-channels"]); .is-on + the
                        chevron flips when on. Clicking a group row expands it
                        in place (in-memory, folded again on reload). A folded
                        group still shows, right under it (.chan--nested, a
                        slight indent), the open
                        channel (e.g. reached from ⌘K) and any with an unread
                        mention; they fold back once left / read. The group
                        row's badge, bold and draft pencil cover only the
                        channels it hides
    #fold-dms               same pin toggle for the DMs section head, beside #new-dm-btn
                        (localStorage["slock:fold-dms"]) — the two fold
                        independently. A folded section shows only pinned rows,
                        the open one, and any with an unread @-mention (or, for
                        DMs, any unread) — those also count in the window title
                        / app badge and blip; a folded-away, un-surfaced channel
                        does none of that. The section head (with its controls)
                        always stays so the fold can be undone. Only rows the
                        sidebar shows as unread count (not notes, closed DMs or
                        unjoined channels).
    Notes section           a .side-sec under Latest, headed "Notes" like
                        Channels: #fold-notes (.fold-btn chevron, .is-on and
                        flipped while folded; localStorage["slock:fold-notes"])
                        folds the whole #note-list, only the open note stays;
                        #new-note-btn (+) opens the new-note form
    #note-list              <ul>, JS fills with #tpl-note-item clones: pinned,
                        then joined, your Personal note first, then by title.
                        Unjoined public notes follow the "Unjoined channels"
                        setting
    #channel-list           <ul>, JS fills with #tpl-channel-item clones; a
                        pinned row carries .chan--pinned + a .row-pin glyph
    #dm-list                <ul>, JS fills with #tpl-dm-item clones; .dm--pinned
                        + .row-pin when pinned. Pins live in
                        localStorage["slock:pinned-channels"] (channel ids;
                        DMs included) and sort to the top of their section
    #new-channel-btn        button
    #new-dm-btn             button
    #me-chip                current user button (opens #me-menu)
      #me-avatar  #me-name
    #me-menu                popup: #profile-btn #notifications-btn (state text in
                            .notif-label, so the bell stays) #sound-btn
                            (new-message blip toggle, device-local
                            localStorage["slock:sound"], .sound-label shows
                            on/off) #theme-btn (.theme-label + one .theme-ic per
                            mode — system/dark/light — JS unhides the current
                            one) #side-hide (desktop only: hides
                            the sidebar — body.side-hidden, localStorage
                            ["slock:side-hidden"]; not shown on phones, and the
                            CSS ignores side-hidden under the phone breakpoint)
                            #admin-btn #logout-btn (message
                            density, sidebar side and view zoom moved into the
                            profile modal)
    #side-resize            desktop drag handle on the sidebar's inner edge;
                            resizes --sidebar-w (double-click resets), width
                            persists in localStorage["slock:sidebar-width"]
  #main
    #channel-header
      #nav-toggle           mobile hamburger (hidden on desktop by CSS)
      #side-show            desktop iconbtn left of the title, shown only while
                            body.side-hidden — brings the sidebar back
      #title-lock           small svg lock, JS shows it for private channels
                            (whose title is then the bare name, no sigil)
      #channel-title        e.g. "# design" or a person's name
      #channel-topic        sits inline to the right of the title; JS toggles
                            [hidden] when the channel has no topic
      #channel-actions      holds #join-btn, #mute-btn (bell icon,
                      `.bell-plain`/`.bell-slash` toggled by mute state),
                      #pins-btn (pinned-messages modal),
                      #pin-channel-btn (pins this channel/DM to the sidebar so
                      it survives collapse — .is-on when pinned; works for DMs),
                      #note-mono-btn (notes only: monospace or chat font on
                      this device — .is-on while monospace),
                      #files-btn (channel attachments modal), #info-btn
                      (details: name, topic, privacy, members, leave, delete),
                      #close-dm-btn (DMs only: hides the conversation from
                      the rail on this device — localStorage
                      ["slock:closed-dms"], purely visual, server untouched;
                      a new message or reopening via the palette restores it),
                      #header-more + #header-menu (phones only, via CSS: the
                      icon row collapses into one "⋯" button; the menu is
                      rebuilt at open time by cloning the non-hidden action
                      buttons — icon, title, click handler — so it always
                      matches the channel; #join-btn stays outside it)
    #message-scroll         the scroll container
      #boot-trace           only while boot is stuck past 15s: what it waited
                            on (startup trace) and a Reload button; JS-built
      #message-loader       "loading older messages" spinner, JS toggles [hidden]
      #message-list         messages go here, oldest first
    #note-view              an open note, JS toggles [hidden] together with
                            body.view-note (which hides #message-scroll and
                            .composer-area); for a note the header's
                            #channel-topic reads "Private note · Saved"
                            ("Saving…", "Offline — …") and #mute-btn,
                            #pins-btn, #files-btn hide, #note-mono-btn shows.
                            Its --note-w (the text column's width) is set by
                            JS from localStorage["slock:note-width"];
                            .note-resizing while a grip is dragged;
                            .note-mono sets the text in the monospace font,
                            the default (localStorage["slock:note-mono"] = "0"
                            for the chat font)
      #note-sheet           the faint surface behind the text column
                            (--note-w plus --note-pad each side); hidden on
                            phones
      .note-grip            --start / --end: drag handles on the sheet's edges
                            (pointer drag sets the width, double-click resets);
                            hidden on phones
      #note-paint           over the editor, clipped to it, clicks pass
                            through: #note-paint-text holds the same text, one
                            <div> per line (.md-h1…6, .md-quote, .md-li,
                            .md-done, .md-hr, .md-fence, .md-pre; table rows
                            .md-th, .md-tsep, .md-tr, .md-alt; .md-top and
                            .md-end on a block's first and last line), its
                            markdown styled inline (.md-mk for the markers,
                            which stay, .md-pipe for a table's; .md-b, .md-i,
                            .md-s, .md-code, .md-link, .md-url).
                            Laid out like the editor and moved with its
                            scroll; only changed lines are redrawn
      #note-editor          <textarea>, the note's whole text: plain, the chat
                            font, centred column, glyphs transparent
                            (#note-paint shows the text). JS rewrites its
                            value when someone else's edit lands, keeping
                            caret, selection and scroll; [readonly] while the
                            text loads
      #note-carets          layer over the editor: one .note-caret per other
                            person in the note (a bar in their avatar colour,
                            --caret, with .note-caret-tag naming them; the tag
                            shows for a few seconds after a move —
                            .note-caret--fresh — and on hover)
      #note-mirror          invisible copy of the editor's text and layout,
                            where caret positions are measured; empty between
                            renders
    #jump-latest            button, appears when scrolled up
    #typing-indicator       JS sets textContent only (in-flow, line reserved;
                            empty text means nobody is typing)
    #composer               <form>
      #composer-mode        edit-mode bar, JS toggles [hidden]; holds
                            .composer-mode-label and #composer-cancel (button)
      #attachment-tray      pending uploads, JS toggles [hidden]
      #composer-input       <textarea>
      #attach-btn           button
      #wrap-btn             button: types "```wrap ```" at the caret (around
                            the selection), caret inside
      #file-input           <input type=file multiple hidden>
      #send-btn             submit
#palette                    Ctrl/⌘+K overlay, JS toggles [hidden]
  #palette-input            <input>
  #palette-hint             the "from:@user in:#channel filetype:pdf" hint line
  #palette-results          <ul>; empty query: "Unread" (unmuted conversations
                            with new messages, newest message first, the open
                            one skipped), then "Recent" (device-local history in
                            localStorage["slock:palette-history"] — places you
                            opened and message searches whose result you picked,
                            newest first, mixed, max 8 shown / 20 kept; the open
                            and unread ones are skipped) then "Suggested" (drafts…).
                            A recent search row (kind `recent-search`) re-runs
                            it in place; each Recent row has a `.pal-forget` ×
                            A `filetype:` query lists its hits under "Files"
                            (not "Messages") and no "Go to" rows.
  #palette-empty            empty state, JS toggles [hidden]
#drop-overlay               veil over #main while files are dragged over it
                            (fixed, sized to #main by JS, no pointer events):
                            .drop-card with .drop-title and .drop-where (the
                            conversation). Only while a channel or DM with its
                            composer is open; elsewhere a drop is refused
#lightbox                   image viewer, JS toggles [hidden]; ←/→, the
                            #lightbox-prev/#lightbox-next arrows and swiping
                            step through the surrounding gallery; clicking the
                            image toggles .lightbox--zoomed (swaps in the
                            full-resolution original, natural size, panned by
                            scrolling)
  #lightbox-img  #lightbox-caption  #lightbox-download  #lightbox-close
#modal-root                 JS mounts dialogs here (see below)
#toasts                     JS appends .toast elements
#connection-banner          "Reconnecting…", JS toggles [hidden] and swaps the
                            text of its last <span> ("Offline — showing saved
                            messages" when reading the offline cache)
```

The composer is a `<textarea>`: Enter sends, Shift+Enter newlines, and JS
auto-grows it by setting `style.height` (the only inline style JS writes).

Typing `:name` in it opens an emoji autocomplete: JS mounts a `ul.emoji-auto`
of `li.emoji-auto-item` (`.emoji-auto-char` + `.emoji-auto-name`, active row
marked `.emoji-auto-item--active`) inside `#composer`, and ↑/↓/Enter/Tab/Esc
belong to that list while it is open. A whole `:name:` token is swapped for
its emoji on send.

Typing `@` (at the start or after whitespace / an opening bracket) opens the
same list for people: `.emoji-auto-avatar` (an `.avatar`) + `.emoji-auto-name`,
and `.emoji-auto-note` ("not in channel") on someone outside the open channel —
mentioning them adds them to it. Members of the channel rank first (their ids
are fetched once, the first time `@` is typed there); yourself and bots are
left out. Picking inserts `@Display Name `.

A rendered mention of a known person is `span.mention[data-user-id]`
(`.mention--me` when it is you); in `#message-list` (Latest included) clicking
it opens that person's DM (your own opens your Personal note).

## Templates (in `index.html`, inside `<template>`)

Each lists the classes JS looks for. Nest them however the design needs.

### Avatars

Every avatar spot — `.msg-avatar`, `.dm-avatar`, `.member-avatar`, `#me-avatar`
and `.avatar-preview` — has the same two children, because a user may or may
not have uploaded a picture:

```html
<span class="avatar-initials"></span>
<img class="avatar-img" alt="" hidden>
```

JS sets `dataset.color` on the avatar element, `textContent` on
`.avatar-initials`, and either points `.avatar-img` at `user.avatar_url` and
unhides it, or leaves it hidden so the coloured initials show. JS must never
write `textContent` on the avatar element itself — that would delete the image.

- `#tpl-message` → root `.msg` (JS sets `dataset.id`, `dataset.userId`,
  `.msg--own`, `.msg--compact` for same-author runs, `.msg--deleted`,
  `.msg--pending`, `.msg--unread-start`, `.msg--pinned`)
  - `.msg-avatar` (an avatar element — see Avatars above)
  - `.msg-author`, `.msg-time`, `.msg-edited` (JS toggles `[hidden]`)
  - `.msg-body` — JS sets rendered content
  - `.msg-attachments` — JS appends attachment clones
  - `.msg-reactions` — JS appends `#tpl-reaction` clones
  - `.msg-actions` with `.msg-react`, `.msg-pin` (star toggle —
    `.star-plain`/`.star-filled` swapped by pinned state, like the mute bell),
    `.msg-reply` (quotes the body into the composer as `> ` lines; hidden for
    body-less messages), `.msg-edit`, `.msg-delete`, `.msg-copy` (copies the
    raw message text; hidden for body-less messages), `.msg-link` (copies a
    deep link to the message). On touch devices the toolbar shows only on a
    long-press (hold ~0.65s roughly in place — the toolbar appears there and
    then, finger still down; JS sets `.msg--held` on the row, cleared by the
    next tap elsewhere or any scroll); taps are non-events. The `.msg--held`
    reveal is unconditional (not gated by a hover media query) because some
    touchscreens misreport `hover: hover`; the `:hover` reveal is gated to
    `(hover: hover) and (pointer: fine)` so emulated hover never opens it
    and text selection is disabled on rows there — `.msg-copy` is the way to
    copy a message on a phone
  - clicking `.msg-author` or `.msg-avatar` opens the author's DM (pointer
    cursor only — deliberately no link styling)
  - a message with `kind: "system"` renders instead as `.msg--system` (built
    by `makeSystemEl`, not the template): a centred `.sys-line` of `.sys-who`
    + predicate + `.sys-time` (full date/time). Ambient — no avatar, no
    actions, no hover/long-press, never counted as unread
- `#tpl-day-divider` → `.day-divider` with `.day-divider-label`
- `#tpl-channel-item` → `.chan` (dataset.id; classes `.chan--active`,
  `.chan--unread`, `.chan--muted`, `.chan--member`, `.chan--private` — CSS
  swaps the `.chan-hash` icon for `.chan-lock` on private channels)
  - `.chan-name`, `.chan-badge` (unread count, JS toggles `[hidden]`)
- `#tpl-channel-group` → `.chan.chan-group` (dataset.group = the lowercased
  prefix, e.g. "bd-"; `.chan--member`, `.chan--unread`, `.chan--draft`,
  `.chan-group--open`; the button carries `aria-expanded`)
  - asterisk `.chan-icon`, `.chan-name` ("bd-*"), `.row-draft`, `.chan-badge`
    (unread of the hidden channels), `.chan-group-chev` (turns when open)
- `#tpl-note-item` → `.chan.note-item` (dataset.id;
  `.chan--active`, `.chan--member`, `.chan--pinned`)
  - document `.chan-icon`, `.chan-name` (the title), `.row-pin`, `.row-lock`
    (JS toggles `[hidden]`; shown on private notes)
- `#tpl-dm-item` → `.dm` (dataset.id, dataset.userId; `.dm--active`,
  `.dm--unread`, `.dm--online`)
  - `.dm-avatar`, `.dm-name`, `.dm-badge`, `.dm-presence`
- `#tpl-attachment-image` → `.att-img` containing `img.att-img-el`
- `#tpl-attachment-file` → `.att-file` with `.att-file-name`,
  `.att-file-meta` (size), and an `a.att-file-link`
- `#tpl-reaction` → `button.reaction` (dataset.emoji; `.reaction--mine`)
  with `.reaction-emoji`, `.reaction-count`
- `#tpl-tray-item` → `.tray-item` with `.tray-item-name`,
  `.tray-item-progress`, `.tray-item-remove`
- `#tpl-palette-item` → `li.pal-item` (dataset.kind = `channel|dm|user|search`,
  dataset.id; `.pal-item--active` for keyboard focus; `.pal-item--unread` puts a red dot on the icon of an unmuted conversation with new messages)
  with `.pal-item-icon`, `.pal-item-title`, `.pal-item-sub`
- `#tpl-search-result` → `li.pal-item.pal-result` with `.res-channel`,
  `.res-author`, `.res-time`, `.res-snippet`
- `#tpl-toast` → `.toast` with `.toast-text` (JS adds `.toast--error`)
- `#tpl-member-row` → `.member` with `.member-avatar`, `.member-name`,
  `.member-meta`, `.member-remove`

## Dialogs

Markup provides one `<template>` per dialog; JS clones into `#modal-root`,
which uses `.modal-open` on `<body>` for scroll locking. Close buttons carry
`.modal-close`; the backdrop is `.modal-backdrop`.

- `#tpl-modal-new-channel` → form `.mform` with `[name=name]`, `[name=topic]`,
  `[name=is_private]`, `.mform-error`, submit `.mform-submit`. As a channel's or note's details (#info-btn) JS appends a `#tpl-members-section` clone, then `.mform-leave` / `.mform-delete`
- `#tpl-modal-new-dm` → `.dm-picker-input`, `.dm-picker-list`
- `#tpl-members-section` → `section.members-sec`: `.members-sec-head` (`.field-label` + `.members-count`), `.members-list`, `.member-add` (JS hides it unless you may add people; holds `.member-add-ic` and `.member-add-input`), `.member-add-list` (matches, `.member--addable`, only while the input has text; Enter adds the first)
- `#tpl-modal-profile` → `[name=display_name]`, `[name=status_text]`,
  `.color-swatches` (JS fills with `button.swatch[data-color]`),
  `.mform-error`, `.mform-submit`, `.mform-about` (small print: repo link and
  `.about-version`, which JS fills with the running build), plus the picture
  controls:
  `.avatar-preview` (an avatar element, see above), `.avatar-upload` (button),
  `.avatar-file` (`input[type=file][accept="image/*"]`, hidden — the button
  clicks it), `.avatar-remove` (button, JS hides it when there is no picture),
  plus the device-local appearance controls: `.combo-swatches` (JS fills with
  `button.combo` preset pairs), `.combo-sidebar` / `.combo-chat`
  (`input[type=color]`) and `.combo-reset` — these save to
  `localStorage["slock:colors"]` and apply immediately, outside the form submit;
  plus display prefs: `.seg[data-setting=density|side|unjoined]` segmented toggles, the
  zoom stepper (`.zoom-range`, `.zoom-step[data-dir]`, `.zoom-val` — click to
  reset to 100%) and the font picker (`.font-select`, JS fills it with curated
  stacks minus faces `document.fonts.check` rules out, plus a Custom… entry
  that reveals `.font-custom` free text and an Upload… entry that clicks the
  hidden `.font-file` input — the uploaded face is stored in IndexedDB, listed
  as "Uploaded: <name>", and `.font-remove` deletes it), all device-local and
  applied on change
- `#tpl-modal-password` → `[name=current_password]`, `[name=new_password]`,
  `[name=confirm_password]`, `.mform-error`, `.mform-submit`
  (JS force-opens this when `must_change_pw` is true and hides its close button
  by adding `.modal--forced`)
- `#tpl-modal-admin` → `.admin-users` (tbody; JS clones `#tpl-admin-row`),
  `.admin-new-form` with `[name=email]`, `[name=display_name]`,
  `[name=is_admin]`, `.admin-new-result` (shows the temp password), `.mform-error`,
  plus a workspace section: `.ws-form` with `[name=workspace_name]` and
  `.ws-save`, `.ws-icon-preview` (an `<img>`), `.ws-icon-upload` (button),
  `.ws-icon-file` (hidden `input[type=file][accept="image/*"]`),
  `.ws-icon-remove` (button, JS hides it when there is no icon), `.ws-error`
- `#tpl-modal-admin` also carries the API-token section: `.tok-form` with
  `[name=token_name]`, `[name=token_scope]` and `.tok-create`; `.tok-list`
  (JS clones `#tpl-token-row` into it); `.tok-result` where the generated
  secret is shown once, with `.tok-secret` and `.tok-copy`; and `.tok-error`
- `#tpl-token-row` → `.trow` (dataset.id) with `.trow-name`, `.trow-scope`,
  `.trow-used` (last used, or "never"), `.trow-active-toggle` (checkbox) and
  `.trow-delete`
- `#tpl-admin-row` → `.arow` with `.arow-name`, `.arow-email`, `.arow-badges`,
  `.arow-admin-toggle`, `.arow-active-toggle`, `.arow-reset`
- `#tpl-modal-confirm` → `.confirm-text`, `.confirm-ok`, `.confirm-cancel`, and
  a `[hidden]` `.confirm-typed` field (`.confirm-typed-label` +
  `.confirm-typed-input`) shown for type-to-confirm: `.confirm-ok` stays
  disabled until the exact text is typed. Deleting a channel (a
  `.mform-leave.mform-delete` button in channel details, creator or admin only)
  asks twice, then uses it with the channel's name
- `#tpl-modal-files` → `.files-title`, `.files-list`, `.files-empty`,
  `.files-more` (pagination button)
- `#tpl-modal-pins` → `.pins-title`, `.pins-list`, `.pins-empty`
- `#tpl-pin-row` → `.prow` (dataset.id) with `.prow-avatar`, `.prow-author`,
  `.prow-time`, `.prow-body` (one-line preview) and `.prow-unpin`; clicking the
  row jumps to the message, the button unpins in place
- `#tpl-file-row` → `.frow` with `.frow-thumb` (`.frow-img` for images —
  clicking it opens the lightbox — else `.frow-icon`), `.frow-name`
  (download link) and `.frow-meta`

## State classes JS sets

| Target | Class / attribute | Meaning |
|---|---|---|
| `<html>` | `data-theme="dark"` / `"light"` | theme choice (default: follow system) |
| `<html>` | `--zoom` (inline style) | view zoom factor, 1 = 100% (`localStorage["slock:zoom"]`); `#app` divides its size by it and sets `zoom` so the scaled view still fills the viewport |
| `<html>` | `--font-sans` (inline style) | UI font stack override (`localStorage["slock:font"]`, absent = stylesheet default); the whole interface derives from this token. An uploaded font's bytes live in IndexedDB (`slock`/`fonts`) and register as the `slock-custom` family at boot |
| `<body>` | `.side-right` / `.side-left` | which side the sidebar sits on |
| `<body>` | `.density-compact` | compact messages: no avatar column, author + time inline (`localStorage["slock:density"]`) |
| `<body>` | `.nav-open` | mobile drawer open |
| `<body>` | `.nav-dragging` | a finger is dragging the drawer; CSS must drop the
  sidebar's transition so it tracks the touch, and JS sets `--nav-drag` (0..1) on
  `<body>` for the partial position |
| `<body>` | `.modal-open` | a dialog is mounted |
| `#app` | `.is-offline` | SSE disconnected |
| `#palette` | `[hidden]` | closed |

Default is `.side-left`; the profile modal's Sidebar toggle switches to
`.side-right` and the choice persists in `localStorage`.

Custom sidebar/chat colours (set in the profile modal) are applied as inline
CSS custom properties on `#sidebar` and `#main`: the picked colour becomes the
surface's base token and the rest of the token set (`--bg-*`, `--text-*`,
`--border*`, `--accent*`) is re-derived from its lightness. Each theme has its
own slot — the modal edits the active theme's — stored in
`localStorage["slock:colors"]` as `{light: {sidebar, chat}, dark: {...}}` hex
values; a missing slot falls back to the built-in default (light: Aubergine,
dark: Midnight). Both
containers set `color: var(--text-1)` so inherited text re-resolves against
the overridden tokens.

## Keyboard

| Keys | Action |
|---|---|
| `Ctrl/⌘+K` | open palette |
| `Esc` | close palette / lightbox / modal, else clear composer focus |
| `↑` `↓` `Enter` | move and pick in the palette |
| `↑` in an empty composer | edit your last message |
| `Enter` / `Shift+Enter` | send / newline |
| `Ctrl/⌘+Shift+K` | new DM |

## Login pages

`login.html`: `#login-form` with `[name=email]`, `[name=password]`,
`#login-error`, `#login-submit`, `#forgot-link`, and `#forgot-form`
(`[name=email]`, `#forgot-error`, `#forgot-done`). Its behaviour is small
enough to live in an inline-free `login.js`. `reset.html`: `#reset-form` with
`[name=new_password]`, `[name=confirm_password]`, `#reset-error`, reading the
token from `?token=`.

## PWA

- `manifest.webmanifest`: name `slock`, `display: standalone`,
  `start_url: /`, `theme_color`/`background_color` matching the design, icons
  at 192/512 plus a maskable 512 and a monochrome 96 badge, all in `icons/`.
- `sw.js`: precache the shell, network-first for navigations, cache-first for
  `/icons/*`. Handles `push` (show notification, set
  `navigator.setAppBadge(badge)`) and `notificationclick` (focus an existing
  client and `postMessage({type:'navigate', url})`, else open the url).
- Offline reads: a second, unversioned cache (`slock-api`) keeps the GETs a channel needs to render: `/api/auth/me`, `/api/channels`, `/api/users`, `/api/workspace`, `/api/version`, each channel's newest `messages` page (no `before`/`after`/`around`, trimmed to the last 100), each note (`/api/notes/{id}`) and the Latest feed's first page (`/api/latest`, no `before`). Lookups ignore the query string, except for the Latest feed, whose query names the feed. Writes, `/api/events` and `/api/files/*` are never cached.
- Stored first: the worker answers those reads from the store at once (`X-Slock-Revalidating: 1`) and fetches the live copy behind it. The live copy is stored, then posted to the page that asked under the id it sent as `X-Slock-Req`: `{type:'api-fresh', id, status, body}`, with `body` null when it was the same or unreachable. Only a direct JSON answer is stored (not a redirect, not another content type), and a 403/404 drops the stored copy. With nothing stored, it goes to the network. A request made with `cache: 'no-cache'` is network-first, the copy answering only when the fetch fails (`X-Slock-Offline: 1`, which flips `#connection-banner` to "Offline").
- The stored `/api/channels` is kept honest about reads: after each mark-read the server accepts, and on each `channel.read` frame (a read on another device), it posts `{type:'channel-read', channel_id}` to the worker, which zeroes that channel's `unread_count` in its stored list (writes to the list are serialised). A `refetchChannels` that the worker could only answer from its store (`X-Slock-Offline`) is ignored: the page's own counts are newer.
- In the page, `api(path, {onFresh})` sends the id and calls `onFresh(data)` once the live copy arrives (or `onFresh(null)`, also after 20s without a reply); `fromStore.has(data)` tells a stored answer. `{fresh: true}` asks for network-first, which is what syncing after a reconnect (`refetchChannels`), the note prefetch and the boot's `/api/version` use (a stored build id is the one before the last deploy). Startup repaints the sidebar, users, workspace and identity from their live copies. A channel page from the store is `st.cached`: it isn't marked read, paged back or given its unread divider until `freshHistory` swaps in the live page. The Latest feed repaints too. A view whose load hasn't answered within 150ms (nothing stored) empties to the loader rather than keep the previous channel on screen.
- Every channel you are in keeps its newest page stored: each time the worker stores a fresh `/api/channels`, it fetches again, one at a time and most recent first, every page that ends before its channel's `last_message_at`, and drops pages of channels no longer listed. Leaving or losing a channel deletes its stored page and note, and every stored Latest feed (`forgetOffline`).
- Shell updates: a new worker deletes the older shell caches only once its own has `/`, `/style.css` and `/app.js`. An install over a bad connection can miss files; until it is complete, lookups (which search the caches oldest first) keep serving the older, complete shell, and each background refresh retries. If the page doesn't know the build id within 3s of boot, it keeps the worker it has rather than register `sw.js?v=dev` over it, and registers for real once the id arrives.
- Every static file carries `X-Slock-Version` (the server's build id). The worker puts a shell file in its cache only when it is a direct answer of its own build, so a background refresh right after a deploy cannot leave one build's `index.html` next to another's `app.js`.
- Boot retries the reads it cannot start without (`/api/auth/me`, then `/api/channels` with `/api/users`) until they land (`untilLoaded`): an attempt still waiting after 10s (doubling to 60s) is dropped and made again, waits between attempts double from 1s to 15s and are cut short by the browser's `online` event or the app coming back to the screen, and `#connection-banner` shows meanwhile. Only a 401 ends it (to the login page).
- Startup trace: until boot has a conversation open, its steps and every API call (sent, answered with status and source — stored, stored after a failed network, network — or dropped/failed, with timings) are noted in memory, plus any uncaught error. Not through after 15s, the notes show in `#boot-trace` on the message pane, headed by the server build, whether a worker controls the page, `navigator.onLine` and the visibility state, and keep updating until boot gets through (then it goes).
- Server-backed dialogs (profile, admin, password, new channel, new DM,
  members, channel details, pins, attachments) refuse to open while offline —
  each `open*Modal` starts with a guard that toasts instead, so no dialog can
  appear whose every control would fail. Reading, scrolling and switching
  channels stay available.
- The store is origin-scoped, not user-scoped, so it is emptied on logout: the
  page posts `{type:'clear-cache'}` to the worker and waits for the reply
  before redirecting. The worker also drops everything if a fresh
  `/api/auth/me` names a different user than the cached one.
