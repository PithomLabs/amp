export function initLyrics(state, emit, on) {
    const contentEl = document.getElementById('lyrics-content');
    const actionsEl = document.getElementById('lyrics-actions');
    const btnApprove = document.getElementById('btn-approve');
    const btnReject = document.getElementById('btn-reject');
    const btnEdit = document.getElementById('btn-edit');
    let editMode = false;
    let fetchController = null;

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
                    contentEl.innerHTML = '<p class="no-lyrics">No lyrics found</p>';
                    actionsEl.classList.add('hidden');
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
            contentEl.innerHTML = '<p class="no-lyrics">Error loading lyrics</p>';
            actionsEl.classList.add('hidden');
        }
    }

    function displayLyrics(lyrics, song) {
        editMode = false;

        const formatted = lyrics.content
            .split('\n')
            .map(line => `<p class="lyric-line">${escapeHtml(line) || '&nbsp;'}</p>`)
            .join('');

        const statusClass = lyrics.status === 'pending' ? 'lyrics-pending-badge' :
                            lyrics.status === 'approved' ? 'lyrics-approved-badge' : '';
        const statusBadge = lyrics.status !== 'approved'
            ? `<span class="lyrics-status-badge ${statusClass}">${lyrics.status}</span>`
            : '';
        const sourceLabel = lyrics.source
            ? `<span class="lyrics-source">via ${lyrics.source}</span>`
            : '';

        const title = song.title || song.fileName.replace(/\.mp3$/i, '');

        contentEl.innerHTML = `
            <div class="lyrics-header">
                <h3>${escapeHtml(title)}</h3>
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
    }

    btnApprove.addEventListener('click', async () => {
        if (!state.currentSong) return;
        await fetch(`/api/songs/${state.currentSong.id}/lyrics/approve`, { method: 'PUT' });
        loadLyrics(state.currentSong);
    });

    btnReject.addEventListener('click', async () => {
        if (!state.currentSong) return;
        await fetch(`/api/songs/${state.currentSong.id}/lyrics/reject`, { method: 'PUT' });
        contentEl.innerHTML = `
            <p class="no-lyrics">Lyrics rejected.
                <a href="#" id="retry-fetch">Retry</a> or paste manually using Edit.
            </p>`;
        actionsEl.classList.remove('hidden');
        btnApprove.style.display = 'none';
        btnReject.style.display = 'none';
        btnEdit.textContent = 'Paste Lyrics';

        document.getElementById('retry-fetch')?.addEventListener('click', async (e) => {
            e.preventDefault();
            contentEl.innerHTML = '<p class="lyrics-loading">Retrying...</p>';
            // Delete existing and re-fetch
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

    on('amp:song-selected', ({ song }) => loadLyrics(song));
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
