# Changes Log

## Genre-Only Tag Bar with Single-Select Filtering

**Date:** 2026-02-06
**File:** `static/js/tags.js` -- `renderTagBar()`

### What changed

- The tag bar now displays **only genre tags** instead of all categories (genre, artist, decade, custom).
- Tag selection is now **single-select**: clicking a genre tag deselects any previously active tag before selecting the new one.
- Clicking the already-active genre tag deselects it, returning the playlist to showing all songs.

### Why

Simplifies the filtering experience. Users typically filter by genre rather than intersecting multiple tag categories.

### What's unaffected

- The right-click tag popover on songs still shows all tag categories.
- Backend tag filtering (`GET /api/songs?tags=ID`) is unchanged.
- Tag creation via the popover input still defaults to the `custom` category.
