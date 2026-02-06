export function initPlaylist(state, emit, on) {
    const playlistEl = document.getElementById('playlist');
    const searchInput = document.getElementById('search-input');

    async function loadSongs(tagIDs = []) {
        let url = '/api/songs';
        if (tagIDs.length > 0) {
            url += `?tags=${tagIDs.join(',')}`;
        }
        try {
            const resp = await fetch(url);
            if (!resp.ok) throw new Error('Failed to load songs');
            const songs = await resp.json();
            state.songs = songs || [];
            state.filteredSongs = [...state.songs];
            renderPlaylist(state.filteredSongs);
            emit('amp:songs-loaded', { songs: state.songs });
        } catch (err) {
            console.error('loadSongs:', err);
            playlistEl.innerHTML = '<li class="empty-state"><p>Error loading songs</p></li>';
        }
    }

    function renderPlaylist(songs) {
        playlistEl.innerHTML = '';
        if (!songs || songs.length === 0) {
            playlistEl.innerHTML = '<li class="empty-state"><p>No songs found</p></li>';
            return;
        }
        songs.forEach((song, idx) => {
            const li = document.createElement('li');
            li.className = 'playlist-item';
            li.dataset.id = song.id;
            if (state.currentSong && state.currentSong.id === song.id) {
                li.classList.add('active');
            }

            const statusDot = song.lyricsStatus
                ? `<span class="lyrics-dot lyrics-${song.lyricsStatus}" title="Lyrics: ${song.lyricsStatus}"></span>`
                : '';

            const title = song.title || song.fileName.replace(/\.mp3$/i, '');
            const artist = song.artist || '';
            const meta = [song.album, song.year].filter(Boolean).join(' \u00b7 ');

            li.innerHTML = `
                <div class="song-info">
                    <span class="song-title">${escapeHtml(title)}</span>
                    ${artist ? `<span class="song-artist">${escapeHtml(artist)}</span>` : ''}
                    ${meta ? `<span class="song-meta">${escapeHtml(meta)}</span>` : ''}
                </div>
                ${statusDot}
            `;

            li.addEventListener('click', () => {
                emit('amp:play-song', { song, index: idx });
            });

            li.addEventListener('contextmenu', (e) => {
                e.preventDefault();
                emit('amp:show-tag-popover', { song, x: e.clientX, y: e.clientY });
            });

            playlistEl.appendChild(li);
        });
    }

    searchInput.addEventListener('input', () => {
        const q = searchInput.value.toLowerCase();
        if (!q) {
            state.filteredSongs = [...state.songs];
        } else {
            state.filteredSongs = state.songs.filter(s =>
                (s.title || '').toLowerCase().includes(q) ||
                (s.artist || '').toLowerCase().includes(q) ||
                s.fileName.toLowerCase().includes(q)
            );
        }
        renderPlaylist(state.filteredSongs);
    });

    on('amp:song-selected', ({ song }) => {
        playlistEl.querySelectorAll('.playlist-item').forEach(li => {
            li.classList.toggle('active', li.dataset.id == song.id);
        });
        const activeLi = playlistEl.querySelector('.playlist-item.active');
        if (activeLi) activeLi.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    });

    on('amp:folder-selected', () => loadSongs());
    on('amp:filter-changed', ({ activeTags }) => {
        loadSongs([...activeTags]);
    });
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
