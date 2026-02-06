export function initLyrics(state, emit, on) {
    const contentEl = document.getElementById('lyrics-content');
    const actionsEl = document.getElementById('lyrics-actions');
    const btnApprove = document.getElementById('btn-approve');
    const btnReject = document.getElementById('btn-reject');
    const btnEdit = document.getElementById('btn-edit');
    const btnDeleteLyrics = document.getElementById('btn-delete-lyrics');

    let editMode = false;
    let fetchController = null;
    let syncedLines = null;
    let currentLyrics = null;
    let currentSong = null;
    let lastCurrentTime = 0;
    let sourceDuration = 0;
    let actualDuration = 0;

    function parseLRC(lrc) {
        const lines = [];
        const regex = /\[(\d{2}):(\d{2})\.(\d{2,3})\](.*)/;
        for (const raw of lrc.split('\n')) {
            const m = raw.match(regex);
            if (m) {
                const min = parseInt(m[1], 10);
                const sec = parseInt(m[2], 10);
                const ms = m[3].length === 2 ? parseInt(m[3], 10) * 10 : parseInt(m[3], 10);
                const time = min * 60 + sec + ms / 1000;
                lines.push({ time, text: m[4] });
            }
        }
        lines.sort((a, b) => a.time - b.time);
        return lines;
    }

    async function loadLyrics(song) {
        if (fetchController) fetchController.abort();
        fetchController = new AbortController();
        const signal = fetchController.signal;

        try {
            const resp = await fetch(`/api/songs/${song.id}/lyrics`, { signal });

            if (resp.status === 404) {
                contentEl.innerHTML = '<p class="lyrics-loading">Fetching lyrics...</p>';
                actionsEl.classList.add('hidden');

                const fetchResp = await fetch(`/api/songs/${song.id}/lyrics/fetch`, {
                    method: 'POST',
                    signal,
                });
                if (fetchResp.ok) {
                    const lyrics = await fetchResp.json();
                    displayLyrics(lyrics, song);
                } else {
                    contentEl.innerHTML = `
                        <p class="no-lyrics">No lyrics found</p>
                        ${importBlockHTML()}`;
                    actionsEl.classList.add('hidden');
                    wireSearchAndImport(song);
                }
                return;
            }

            if (resp.ok) {
                const lyrics = await resp.json();
                displayLyrics(lyrics, song);
            }
        } catch (e) {
            if (e.name === 'AbortError') return;
            console.error('loadLyrics:', e);
            contentEl.innerHTML = `
                <p class="no-lyrics">Error loading lyrics</p>
                ${importBlockHTML()}`;
            actionsEl.classList.add('hidden');
            wireSearchAndImport(song);
        }
    }

    function displayLyrics(lyrics, song) {
        editMode = false;
        currentLyrics = lyrics;
        currentSong = song;
        sourceDuration = lyrics.sourceDuration || 0;

        let formatted;
        if (lyrics.syncedContent) {
            syncedLines = parseLRC(lyrics.syncedContent);
            formatted = syncedLines
                .map(line => `<p class="lyric-line" data-time="${line.time}">${escapeHtml(line.text) || '&nbsp;'}</p>`)
                .join('');
        } else {
            syncedLines = null;
            formatted = lyrics.content
                .split('\n')
                .map(line => `<p class="lyric-line">${escapeHtml(line) || '&nbsp;'}</p>`)
                .join('');
        }

        const statusClass = lyrics.status === 'pending' ? 'lyrics-pending-badge' :
                            lyrics.status === 'approved' ? 'lyrics-approved-badge' : '';
        const statusBadge = lyrics.status !== 'approved'
            ? `<span class="lyrics-status-badge ${statusClass}">${lyrics.status}</span>`
            : '';
        const sourceLabel = lyrics.source
            ? `<span class="lyrics-source">via ${lyrics.source}</span>`
            : '';

        const title = song.title || song.fileName.replace(/\.mp3$/i, '');
        const metaParts = [song.artist, song.album, song.year, song.genre].filter(Boolean);
        const metaLine = metaParts.length > 0
            ? `<div class="lyrics-song-meta">${escapeHtml(metaParts.join(' \u00b7 '))}</div>`
            : '';

        contentEl.innerHTML = `
            <div class="lyrics-header">
                <h3>${escapeHtml(title)}</h3>
                ${metaLine}
                <div class="lyrics-meta">${statusBadge} ${sourceLabel}</div>
            </div>
            <div class="lyrics-body">${formatted}</div>
        `;

        if (lyrics.status === 'pending') {
            actionsEl.classList.remove('hidden');
            btnApprove.style.display = '';
            btnReject.style.display = '';
            btnEdit.textContent = 'Edit';
        } else if (lyrics.status === 'approved') {
            actionsEl.classList.remove('hidden');
            btnApprove.style.display = 'none';
            btnReject.style.display = 'none';
            btnEdit.textContent = 'Edit';
        } else {
            actionsEl.classList.add('hidden');
        }

        syncToTime(lastCurrentTime);
    }

    function syncToTime(currentTime) {
        if (!syncedLines || syncedLines.length === 0) return;
        let activeIdx = -1;
        for (let i = syncedLines.length - 1; i >= 0; i--) {
            if (syncedLines[i].time <= currentTime) {
                activeIdx = i;
                break;
            }
        }
        const lineEls = contentEl.querySelectorAll('.lyric-line[data-time]');
        lineEls.forEach((el, i) => {
            if (i === activeIdx) {
                if (!el.classList.contains('lyric-active')) {
                    el.classList.add('lyric-active');
                    el.scrollIntoView({ behavior: 'smooth', block: 'center' });
                }
            } else {
                el.classList.remove('lyric-active');
            }
        });
    }

    on('amp:timeupdate', ({ currentTime, duration }) => {
        lastCurrentTime = currentTime;
        actualDuration = duration || 0;
        syncToTime(currentTime);
    });

    btnApprove.addEventListener('click', async () => {
        if (!state.currentSong) return;
        const resp = await fetch(`/api/songs/${state.currentSong.id}/lyrics/approve`, { method: 'PUT' });
        if (resp.ok && currentLyrics) {
            currentLyrics.status = 'approved';
            displayLyrics(currentLyrics, currentSong || state.currentSong);
        } else {
            loadLyrics(state.currentSong);
        }
    });

    btnReject.addEventListener('click', async () => {
        if (!state.currentSong) return;
        await fetch(`/api/songs/${state.currentSong.id}/lyrics/reject`, { method: 'PUT' });
        contentEl.innerHTML = `
            <p class="no-lyrics">Lyrics rejected.
                <a href="#" id="retry-fetch">Retry</a> or paste manually using Edit.
            </p>
            ${importBlockHTML()}`;
        actionsEl.classList.remove('hidden');
        btnApprove.style.display = 'none';
        btnReject.style.display = 'none';
        btnEdit.textContent = 'Paste Lyrics';

        wireSearchAndImport(state.currentSong);

        document.getElementById('retry-fetch')?.addEventListener('click', async (e) => {
            e.preventDefault();
            contentEl.innerHTML = '<p class="lyrics-loading">Retrying...</p>';
            const song = state.currentSong;
            const resp = await fetch(`/api/songs/${song.id}/lyrics/fetch`, { method: 'POST' });
            if (resp.ok) {
                const lyrics = await resp.json();
                displayLyrics(lyrics, song);
            } else {
                contentEl.innerHTML = '<p class="no-lyrics">Still no lyrics found</p>';
            }
        });
    });

    btnEdit.addEventListener('click', () => {
        if (!state.currentSong) return;
        if (!editMode) {
            const lyricsBody = contentEl.querySelector('.lyrics-body');
            const text = lyricsBody
                ? [...lyricsBody.querySelectorAll('.lyric-line')].map(p => p.textContent).join('\n')
                : '';
            if (lyricsBody) {
                lyricsBody.innerHTML = `<textarea class="lyrics-editor">${escapeHtml(text)}</textarea>`;
            } else {
                contentEl.innerHTML = `<div class="lyrics-body"><textarea class="lyrics-editor"></textarea></div>`;
            }
            btnEdit.textContent = 'Save';
            editMode = true;
        } else {
            const textarea = contentEl.querySelector('.lyrics-editor');
            if (!textarea) return;
            fetch(`/api/songs/${state.currentSong.id}/lyrics`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ content: textarea.value }),
            }).then(() => loadLyrics(state.currentSong));
        }
    });

    btnDeleteLyrics.addEventListener('click', async () => {
        if (!state.currentSong) return;
        if (!confirm('Delete lyrics for this song?')) return;
        const resp = await fetch(`/api/songs/${state.currentSong.id}/lyrics`, { method: 'DELETE' });
        if (resp.ok) {
            currentLyrics = null;
            syncedLines = null;
            sourceDuration = 0;
            actualDuration = 0;
            contentEl.innerHTML = `
                <p class="no-lyrics">No lyrics found</p>
                ${importBlockHTML()}`;
            actionsEl.classList.add('hidden');
            wireSearchAndImport(state.currentSong);
            emit('amp:lyrics-deleted', { songId: state.currentSong.id });
        }
    });

    on('amp:song-deleted', ({ songId }) => {
        if (state.currentSong && state.currentSong.id === songId) {
            state.currentSong = null;
            currentLyrics = null;
            syncedLines = null;
            sourceDuration = 0;
            actualDuration = 0;
            contentEl.innerHTML = '<div class="empty-state"><p>Select a song to view lyrics</p></div>';
            actionsEl.classList.add('hidden');
        }
    });

    function importBlockHTML() {
        return `
            <div class="import-url-row">
                <input type="text" id="import-url-input" class="import-url-input"
                       placeholder="Paste LRCLIB URL..." />
                <button id="btn-search-url" class="btn btn-primary btn-import-url">Search</button>
            </div>
            <textarea id="import-preview" class="import-preview" readonly style="display:none"></textarea>
            <div id="import-action-row" class="import-action-row" style="display:none">
                <button id="btn-do-import" class="btn btn-primary">Import</button>
            </div>
            <p class="import-url-hint">e.g. https://lrclib.net/api/search?q=missing+you+john+waite</p>`;
    }

    function wireSearchAndImport(song) {
        const btnSearch = document.getElementById('btn-search-url');
        const input = document.getElementById('import-url-input');
        const preview = document.getElementById('import-preview');
        const actionRow = document.getElementById('import-action-row');
        const btnImport = document.getElementById('btn-do-import');
        if (!btnSearch || !input) return;

        btnSearch.addEventListener('click', async () => {
            const url = input.value.trim();
            if (!url) return;
            btnSearch.textContent = 'Searching...';
            btnSearch.disabled = true;
            try {
                const resp = await fetch(`/api/songs/${song.id}/lyrics/preview-url`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ url }),
                });
                if (resp.ok) {
                    const data = await resp.json();
                    const text = data.syncedLyrics || data.plainLyrics || '';
                    preview.value = text;
                    preview.style.display = '';
                    actionRow.style.display = '';
                } else {
                    const err = await resp.json();
                    input.value = '';
                    input.placeholder = err.error || 'Search failed, try another URL';
                    preview.style.display = 'none';
                    actionRow.style.display = 'none';
                }
            } catch {
                input.value = '';
                input.placeholder = 'Search failed';
                preview.style.display = 'none';
                actionRow.style.display = 'none';
            } finally {
                btnSearch.textContent = 'Search';
                btnSearch.disabled = false;
            }
        });

        if (btnImport) {
            btnImport.addEventListener('click', async () => {
                const url = input.value.trim();
                if (!url) return;
                btnImport.textContent = 'Importing...';
                btnImport.disabled = true;
                try {
                    const resp = await fetch(`/api/songs/${song.id}/lyrics/import-url`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({ url }),
                    });
                    if (resp.ok) {
                        const lyrics = await resp.json();
                        displayLyrics(lyrics, song);
                    } else {
                        const err = await resp.json();
                        input.value = '';
                        input.placeholder = err.error || 'Import failed, try another URL';
                    }
                } catch {
                    input.placeholder = 'Import failed';
                } finally {
                    btnImport.textContent = 'Import';
                    btnImport.disabled = false;
                }
            });
        }
    }

    on('amp:song-selected', ({ song }) => {
        syncedLines = null;
        sourceDuration = 0;
        actualDuration = 0;
        loadLyrics(song);
    });
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
