# Lyric Synchronization Issue Analysis & Fix Plan

## Problem Description
Timed sync lyrics (LRC) trigger earlier than expected.
Specific Case: "Hands to Heaven".
*   User File Duration: 4:43 (283s)
*   User Observation: Lyrics trigger at 0:19.
*   Actual Lyrics Data: Timestamps start at `[00:19.23]`.
*   Source Duration (LRCLIB): 4:20 (260s).

## Root Cause Analysis
**1. Version Mismatch (Primary Cause)**
The user has the **Album Version** (4:43), which likely has a longer intro.
The system downloaded lyrics for the **Radio Edit** (4:20), where singing starts earlier (at ~19s).
Because LRC timestamps are absolute, the lyrics for line 1 appear at 19s. But in the user's longer version, the singing doesn't start until later (e.g., 42s). The lyrics are technically "correct" for the *other* version of the song, but "early" for this one.

**2. Missing Duration Validation**
The current `LyricsService` fetches lyrics based solely on Artist and Title. It accepts the first result it finds without checking if the duration of the lyrics matches the duration of the local file.

**3. Data Anomaly (Contributing Factor)**
Investigation revealed the local `songs` table has a duration of `0.0` for this specific track.
`Hands To Heaven | 0.0 | 260.0`
This suggests the file metadata wasn't scanned correctly. Even if we added duration validation, it would fail or be skipped because the system thinks the song length is 0.

## Proposed Fix: Duration-Aware Fetching

We need to modify the `LyricsService` to prioritize results that match the song's duration.

### Plan
1.  **Modify `internal/service/lyrics.go`**:
    *   Update `FetchLyrics` to take the song's `Duration` into account.
    *   When searching LRCLIB (`searchLRCLIB`), iterate through results and pick the one with `abs(result.Duration - song.Duration) < Threshold` (e.g., 5-10 seconds).
    *   If `fetchFromLRCLIB` (exact match endpoint) returns a result with a mismatched duration, discard it or treat it as a fallback, and try searching instead.
    
2.  **Handle 0.0 Duration**:
    *   If `song.Duration` is 0, we cannot validate. We should probably accept what we find (current behavior) but maybe flag it?
    *   The user might need to re-scan the library to fix the `0.0` durations.

3.  **Refine Search Logic**:
    *   Current: `fetchFromLRCLIB` (Get) -> `searchLRCLIB` (Search).
    *   New:
        *   Call `searchLRCLIB` directly? Or search if Get fails validation?
        *   `searchLRCLIB` returns a list. We should parse *all* results and find the best duration match.

### Implementation Detail
Ideally, we define a tolerance, e.g., `+/- 4 seconds`.
If `abs(local - source) <= 4`, it's a match.
If `local == 0`, ignore validation (graceful degradation).

## Verification
1.  Update the code.
2.  Because "Hands to Heaven" has `0.0` duration in DB, the fix **won't immediately work** for this specific entry unless we also fix the duration.
3.  However, for *other* songs with valid durations, this prevents version mismatches.

## Immediate Action for User
To fix "Hands to Heaven" specifically:
1.  We need to force an update of the song duration (Re-scan?).
2.  Delete the incorrect lyrics.
3.  Let the new logic fetch the correct version (283s).
