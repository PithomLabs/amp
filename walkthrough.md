# Lyric Sync Fix Walkthrough

## Problem
Users reported that timed lyrics were displaying earlier than expected.
Analysis revealed that the system was comparing the local MP3 duration with the duration provided by the lyrics source (LRCLIB). If they differed (e.g., due to silence at the end of the track), the system applied a linear time scale adjustment.
**Example**: If source was 185s and local was 180s, the system sped up the lyric clock by ~2.7%, causing lyrics effectively to play "fast" and appear early.

## Solution
We determined that most duration discrepancies are due to silence padding, not tempo differences. Therefore, linear scaling is incorrect.
We removed the automatic scaling logic in `static/js/lyrics.js`. The lyrics now use the player's `currentTime` directly.

## Changes

### `static/js/lyrics.js`
Removed the calculation of `timeForSync` based on ratio.

```diff
     on('amp:timeupdate', ({ currentTime, duration }) => {
         lastCurrentTime = currentTime;
         actualDuration = duration || 0;
-        let timeForSync = currentTime;
-        if (sourceDuration > 0 && actualDuration > 0 && sourceDuration !== actualDuration) {
-            timeForSync = currentTime * (sourceDuration / actualDuration);
-        }
-        syncToTime(timeForSync);
+        syncToTime(currentTime);
     });
```

## Verification
1.  **Test**: Play a song where `source_duration` != local `duration`.

## Phase 2: Duration-Aware Fetching (Fixing Version Mismatches)

### Problem
Even after fixing the sync scaling, some songs (e.g., "Hands to Heaven") were completely out of sync (lyrics starting at 0:19 vs audio at 0:42).
**Cause**: Version mismatch. The user had the **Album Version** (4:43), but the system fetched lyrics for the **Radio Edit** (4:20). Since timestamps are absolute, the Radio Edit timestamps were wrong for the Album Version.

### Solution
Modified `LyricsService` to enforce duration validation when fetching lyrics.
1.  **Strict Validation**: When fetching by exact match, if `abs(song.Duration - lyric.Duration) > 15s`, discard the result.
2.  **Smart Search**: When searching, prioritize results that match the song's duration (within 15s tolerance).

### Changes
*   `internal/service/lyrics.go`: Updated `searchLRCLIB` to accept `targetDuration`. Added validation logic to `FetchLyrics`.

### Verification
*   **Test**: "Hands to Heaven" (Duration 283s).
    *   Old behavior: Fetched Radio Edit (260s) -> Mismatch -> Sync fail.
    *   New behavior: Discards Radio Edit (diff 23s > 15s). Searches for Album Version. If found, sync is correct. If not found, returns no lyrics (better than broken lyrics).

