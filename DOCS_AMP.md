# AMP - Audio MP3 Player

Comprehensive plan for building an HTTP-based MP3 player with lyrics fetching, tagging, and a Celluloid-inspired UI.

---

## 1. Project Structure

```
amp/
├── main.go                  # Entry point, server setup
├── go.mod
├── go.sum
├── amp.db                   # SQLite database (auto-created)
├── internal/
│   ├── server/
│   │   └── server.go        # Chi router, middleware, route registration
│   ├── handler/
│   │   ├── pages.go          # HTML page handlers
│   │   ├── api_files.go      # MP3 file listing/scanning endpoints
│   │   ├── api_player.go     # Stream/serve MP3 audio
│   │   ├── api_lyrics.go     # Lyrics fetch, approve, reject
│   │   ├── api_tags.go       # Tag CRUD, metadata analysis
│   │   └── api_folders.go    # Folder selection/browsing
│   ├── service/
│   │   ├── scanner.go        # Scan folder for MP3 files, extract metadata
│   │   ├── lyrics.go         # Lyrics fetching logic (Google scrape + fallbacks)
│   │   ├── tagger.go         # Genre/artist analysis from filenames + ID3 tags
│   │   └── player.go         # Audio file serving with range support
│   ├── store/
│   │   ├── db.go             # SQLite connection, migrations
│   │   ├── songs.go          # Song CRUD
│   │   ├── lyrics.go         # Lyrics CRUD (with approval status)
│   │   └── tags.go           # Tags CRUD
│   └── model/
│       └── model.go          # Shared data types
├── static/
│   ├── css/
│   │   └── style.css         # All styles, dark/light mode via CSS variables
│   ├── js/
│   │   ├── app.js            # Main app controller
│   │   ├── player.js         # Audio playback, controls, progress
│   │   ├── playlist.js       # Right sidebar file list
│   │   ├── lyrics.js         # Left sidebar lyrics display + approval UI
│   │   ├── tags.js           # Tag bar, filtering
│   │   └── folder.js         # Folder selection modal
│   └── icons/                # SVG icons for controls
└── templates/
    └── index.html            # Single page HTML shell
```

---

## 2. Database Schema (modernc SQLite)

```sql
CREATE TABLE IF NOT EXISTS songs (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    file_path   TEXT NOT NULL UNIQUE,
    file_name   TEXT NOT NULL,
    title       TEXT,         -- parsed or from ID3
    artist      TEXT,         -- parsed or from ID3
    album       TEXT,         -- from ID3 if available
    duration    REAL,         -- seconds, from ID3 if available
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS lyrics (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    song_id     INTEGER NOT NULL UNIQUE REFERENCES songs(id) ON DELETE CASCADE,
    content     TEXT NOT NULL,
    source      TEXT,          -- 'google', 'lrclib', 'manual'
    status      TEXT NOT NULL DEFAULT 'pending',  -- 'pending', 'approved', 'rejected'
    fetched_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    reviewed_at DATETIME
);

CREATE TABLE IF NOT EXISTS tags (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS song_tags (
    song_id     INTEGER NOT NULL REFERENCES songs(id) ON DELETE CASCADE,
    tag_id      INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    source      TEXT NOT NULL DEFAULT 'auto',  -- 'auto' or 'manual'
    PRIMARY KEY (song_id, tag_id)
);
```

Migrations run automatically on startup in `store/db.go`.

---

## 3. Backend (Go + Chi)

### 3.1 Server Setup (`main.go`, `internal/server/`)

- Parse CLI flags: `--port` (default 8080), `--db` (default `./amp.db`)
- Initialize SQLite via `modernc.org/sqlite` with `database/sql`
- Run migrations
- Register Chi router with middleware: `Logger`, `Recoverer`, `Compress`
- Mount static file server for `/static/`
- Start HTTP server

### 3.2 API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Serve `index.html` |
| GET | `/api/folders/browse?path=` | List subdirectories for folder picker |
| POST | `/api/folders/select` | Set active folder, trigger scan |
| GET | `/api/songs` | List all scanned songs (with tags, lyrics status) |
| GET | `/api/songs/{id}/stream` | Stream MP3 with HTTP Range support |
| GET | `/api/songs/{id}/lyrics` | Get lyrics for a song |
| POST | `/api/songs/{id}/lyrics/fetch` | Trigger lyrics fetch for a song |
| PUT | `/api/songs/{id}/lyrics/approve` | Approve fetched lyrics |
| PUT | `/api/songs/{id}/lyrics/reject` | Reject fetched lyrics |
| PUT | `/api/songs/{id}/lyrics` | Manually edit/save lyrics |
| GET | `/api/tags` | List all tags |
| POST | `/api/tags` | Create a new tag |
| DELETE | `/api/tags/{id}` | Delete a tag |
| POST | `/api/songs/{id}/tags` | Add tag to song |
| DELETE | `/api/songs/{id}/tags/{tagId}` | Remove tag from song |
| POST | `/api/songs/analyze` | Analyze filenames/ID3, auto-generate genre/artist tags |

### 3.3 MP3 Streaming

`api_player.go` serves MP3 files using `http.ServeContent` which handles:
- `Range` headers for seeking
- Proper `Content-Type: audio/mpeg`
- `Content-Length` and `Accept-Ranges`

### 3.4 Folder Browsing

`api_folders.go` provides a server-side directory listing so the frontend modal can navigate the filesystem. Returns JSON array of directory names at a given path. Restricts traversal to reasonable boundaries (no symlink following outside the base).

### 3.5 MP3 Scanning (`service/scanner.go`)

When a folder is selected:
1. Walk directory for `*.mp3` files (non-recursive by default, option to include subdirs)
2. For each file, attempt ID3 tag extraction using `github.com/dhowden/tag`
3. Parse filename as fallback: strip `.mp3`, split on ` - ` for artist/title patterns
4. Upsert into `songs` table

### 3.6 Lyrics Fetching (`service/lyrics.go`)

**Primary approach (as requested) - Google scrape:**

1. Build search URL from filename: strip `.mp3`, replace spaces with `+`, append `+lyrics`
   - Example: `chris daughtry home lyrics.mp3` -> `https://www.google.com/search?q=chris+daughtry+home+lyrics`
2. HTTP GET with a browser-like `User-Agent`
3. Parse HTML response, look for lyrics in known div structures

**Suggested better alternatives (in priority order):**

1. **LRCLIB API** (https://lrclib.net) - Free, no auth, returns plain lyrics and synced LRC
   - `GET https://lrclib.net/api/search?q={artist}+{title}`
   - No rate limits, reliable, purpose-built for lyrics
   - Returns both plain and timed lyrics

2. **Genius API** (https://genius.com) - Free tier with API key
   - Search endpoint + scrape lyrics from song page
   - Requires registration for API key

3. **Manual entry** - User can paste lyrics directly

**Recommended implementation:** Try LRCLIB first, fall back to Google scrape, allow manual entry. This is configurable in the lyrics service.

### 3.7 Lyrics Approval Workflow

```
[Song first played]
    -> Check DB for approved lyrics
    -> If none, trigger fetch
    -> Store with status='pending'
    -> Display to user with Approve/Reject/Edit buttons

[User approves]  -> status='approved', reviewed_at=now
[User rejects]   -> status='rejected', reviewed_at=now
                  -> Option to retry fetch or enter manually
[User edits]     -> Update content, status='approved'
```

Lyrics are only fetched on **first play** of a song. Subsequent plays use the stored version (approved, pending, or show "no lyrics" if rejected).

### 3.8 Metadata Analysis / Tagging (`service/tagger.go`)

When "Analyze" is triggered:
1. Iterate all songs in the current folder
2. Extract artist names from ID3 tags or filename parsing
3. Use a simple genre-keyword heuristic or ID3 genre field
4. Create tags for each unique artist and genre found
5. Auto-associate songs with their respective tags (`source='auto'`)

Users can also add arbitrary custom tags via the tag bar (`source='manual'`).

---

## 4. Frontend (Plain HTML/CSS/JS)

### 4.1 Layout (Celluloid-inspired)

```
┌─────────────────────────────────────────────────────┐
│  [AMP]                              [☀/🌙] [📂]    │  <- Header bar
├──────────────────┬──────────────────────────────────┤
│                  │                                  │
│   LYRICS PANEL   │         PLAYLIST PANEL           │
│   (left side)    │         (right side)             │
│                  │                                  │
│   Scrollable     │   Scrollable list of MP3 files   │
│   lyrics text    │   Highlight current playing      │
│                  │   Click to play                  │
│                  │                                  │
│  [Approve]       │                                  │
│  [Reject]        │                                  │
│  [Edit]          │                                  │
│                  │                                  │
├──────────────────┴──────────────────────────────────┤
│  [Tag1] [Tag2] [Tag3] [+ Add Tag]                   │  <- Tag bar
├─────────────────────────────────────────────────────┤
│   advancement bar (seek)                             │
│  ◀◀  ▶/❚❚  ▶▶     0:00 / 3:45      🔀  [metadata] │  <- Controls
└─────────────────────────────────────────────────────┘
```

### 4.2 CSS Approach

- CSS custom properties (variables) for theming
- Two themes: `[data-theme="light"]` and `[data-theme="dark"]`
- Default to system preference via `prefers-color-scheme`, toggleable
- Minimal, flat design inspired by GNOME Celluloid
- Responsive: on narrow screens, lyrics panel collapses to a tab

```css
:root, [data-theme="light"] {
    --bg-primary: #fafafa;
    --bg-secondary: #ffffff;
    --bg-tertiary: #f0f0f0;
    --text-primary: #2d2d2d;
    --text-secondary: #6b6b6b;
    --accent: #3584e4;
    --border: #e0e0e0;
}

[data-theme="dark"] {
    --bg-primary: #1e1e1e;
    --bg-secondary: #2d2d2d;
    --bg-tertiary: #383838;
    --text-primary: #eeeeee;
    --text-secondary: #aaaaaa;
    --accent: #62a0ea;
    --border: #444444;
}
```

### 4.3 JavaScript Architecture

No build step. Plain ES modules loaded via `<script type="module">`.

- **app.js** - State management (current song, playlist, theme), event bus using `CustomEvent` on `document`
- **player.js** - Wraps `HTMLAudioElement`, handles play/pause/next/prev/seek/shuffle, progress bar updates via `requestAnimationFrame`
- **playlist.js** - Fetches song list, renders right sidebar, handles click-to-play, highlights active song, filters by selected tags
- **lyrics.js** - Fetches/displays lyrics on song change, shows approval UI for pending lyrics, handles edit mode
- **tags.js** - Renders tag bar, handles add/remove, filters playlist when tags are clicked
- **folder.js** - Modal for browsing and selecting a folder

### 4.4 Audio Playback

Uses the standard `<audio>` element:
```js
const audio = new Audio();
audio.src = `/api/songs/${songId}/stream`;
```
- Progress: `audio.currentTime`, `audio.duration`, `timeupdate` event
- Seeking: set `audio.currentTime` on progress bar click
- Range requests handled by the Go backend automatically

### 4.5 Folder Selection Modal

- Opens as a centered overlay
- Shows current path as breadcrumbs
- Lists subdirectories as clickable items
- "Select This Folder" button confirms choice
- Triggers backend scan, then refreshes playlist

### 4.6 Lyrics Approval UI

When a song with `status='pending'` lyrics plays:
- Lyrics display in the left panel with a subtle "pending review" indicator
- Three action buttons below the lyrics:
  - **Approve** - marks as approved, lyrics persist
  - **Reject** - marks as rejected, option to retry or enter manually
  - **Edit** - opens inline textarea to modify lyrics before approving

When lyrics are `approved`, buttons are hidden (or shown as a small edit icon).

### 4.7 Tag Bar

- Horizontal scrollable bar above the player controls
- Each tag is a clickable chip/pill
- Active tags filter the playlist (intersection: songs matching ALL selected tags)
- "+" button opens a small input to create a new tag or select from existing
- Tags can be associated per-song or used as global filters

---

## 5. Go Dependencies

```
github.com/go-chi/chi/v5          # HTTP router
modernc.org/sqlite                 # Pure-Go SQLite
github.com/dhowden/tag             # ID3 tag reading
golang.org/x/net/html              # HTML parsing (for Google scrape fallback)
```

No other external dependencies. Keep it minimal.

---

## 6. Build & Run

```bash
# Initialize module
go mod init amp

# Run
go run main.go --port 8080

# Or build
go build -o amp .
./amp --port 8080
```

Opens at `http://localhost:8080`. No separate frontend build step required.

---

## 7. Implementation Order

1. **Project scaffolding** - `go mod init`, directory structure, `main.go` with Chi server serving static files and `index.html`
2. **SQLite setup** - Connection, migrations, schema creation
3. **Folder browsing + MP3 scanning** - Browse API, scan endpoint, store songs
4. **Audio streaming** - Serve MP3 with range support
5. **Frontend shell** - `index.html` layout, CSS theming, dark/light toggle
6. **Playlist UI** - Fetch songs, render list, click to play
7. **Player controls** - Play/pause, next/prev, progress bar, time display, shuffle
8. **Lyrics fetching** - LRCLIB + Google fallback implementation
9. **Lyrics display + approval workflow** - Left panel, approve/reject/edit UI
10. **ID3 metadata extraction + auto-tagging** - Scanner enhancement, tag generation
11. **Tag bar UI** - Display, filter, add/remove tags
12. **Polish** - Responsive layout, error handling, edge cases

---

## 8. Suggestions & Notes

- **Google scraping reliability**: Google actively blocks automated requests and changes their HTML structure frequently. The LRCLIB API is a much more reliable primary source. I recommend using LRCLIB as default with Google as an optional fallback.

- **Synced lyrics**: LRCLIB provides timed LRC lyrics. A future enhancement could highlight lyrics line-by-line as the song plays.

- **ID3 tags**: Many MP3 files have rich ID3 metadata (artist, album, genre, year). The `dhowden/tag` library extracts all of this, which is more reliable than filename parsing.

- **Recursive scanning**: The folder scanner can optionally recurse into subdirectories. This should be a toggle in the folder selection modal.

- **Keyboard shortcuts**: Consider adding: Space (play/pause), Left/Right arrows (seek), N/P (next/prev).
