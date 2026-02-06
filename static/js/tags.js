export function initTags(state, emit, on) {
    const tagBar = document.getElementById('tag-bar');
    const popover = document.getElementById('tag-popover');
    const popoverTags = document.getElementById('popover-tags');
    const popoverInput = document.getElementById('popover-tag-input');
    let allTags = [];
    let popoverSong = null;

    async function loadTags() {
        try {
            const resp = await fetch('/api/tags');
            if (!resp.ok) return;
            allTags = (await resp.json()) || [];
            renderTagBar();
        } catch (err) {
            console.error('loadTags:', err);
        }
    }

    function renderTagBar() {
        tagBar.innerHTML = '';
        if (allTags.length === 0) return;

        // Show "Clear" button when any tags are active
        if (state.activeTags.size > 0) {
            const clearBtn = document.createElement('span');
            clearBtn.className = 'tag-pill tag-clear';
            clearBtn.textContent = 'Clear';
            clearBtn.addEventListener('click', () => {
                state.activeTags.clear();
                renderTagBar();
                emit('amp:filter-changed', { activeTags: state.activeTags });
            });
            tagBar.appendChild(clearBtn);
        }

        // Only show genre tags
        const genreTags = allTags.filter(t => t.category === 'genre');
        for (const tag of genreTags) {
            const pill = document.createElement('span');
            pill.className = 'tag-pill';
            pill.dataset.category = tag.category;
            pill.dataset.id = tag.id;
            if (state.activeTags.has(tag.id)) pill.classList.add('active');

            pill.innerHTML = `${escapeHtml(tag.name)} <span class="tag-count">${tag.count || 0}</span>`;

            pill.addEventListener('click', () => {
                if (state.activeTags.has(tag.id)) {
                    state.activeTags.delete(tag.id);
                } else {
                    state.activeTags.add(tag.id);
                }
                renderTagBar();
                emit('amp:filter-changed', { activeTags: state.activeTags });
            });

            tagBar.appendChild(pill);
        }
    }

    on('amp:show-tag-popover', async ({ song, x, y }) => {
        popoverSong = song;

        // Fetch latest tags for this song
        let songTags = song.tags || [];
        try {
            const resp = await fetch(`/api/songs/${song.id}`);
            if (resp.ok) {
                const data = await resp.json();
                songTags = data.tags || [];
            }
        } catch (_) {}

        // Remove previous delete section if any
        const oldDelete = popover.querySelector('.popover-delete');
        if (oldDelete) oldDelete.remove();

        popover.classList.remove('hidden');

        // Position with viewport clamping
        const pw = 240;
        const ph = 200;
        const vw = window.innerWidth;
        const vh = window.innerHeight;
        popover.style.left = `${Math.min(x, vw - pw)}px`;
        popover.style.top = `${Math.min(y, vh - ph)}px`;

        popoverTags.innerHTML = songTags.map(t =>
            `<span class="tag-pill" data-category="${t.category}">
                ${escapeHtml(t.name)}
                <button class="tag-remove" data-tag-id="${t.id}">&times;</button>
            </span>`
        ).join('');

        popoverTags.querySelectorAll('.tag-remove').forEach(btn => {
            btn.addEventListener('click', async () => {
                await fetch(`/api/songs/${song.id}/tags/${btn.dataset.tagId}`, { method: 'DELETE' });
                loadTags();
                // Re-trigger popover to refresh
                emit('amp:show-tag-popover', { song, x, y });
            });
        });

        // Add delete song option
        const deleteSection = document.createElement('div');
        deleteSection.className = 'popover-delete';
        deleteSection.innerHTML = '<button class="popover-delete-btn">Delete Song</button>';
        popover.appendChild(deleteSection);

        deleteSection.querySelector('.popover-delete-btn').addEventListener('click', async () => {
            const title = song.title || song.fileName.replace(/\.mp3$/i, '');
            if (!confirm(`Delete "${title}" from library?`)) return;
            const resp = await fetch(`/api/songs/${song.id}`, { method: 'DELETE' });
            if (resp.ok) {
                popover.classList.add('hidden');
                popoverSong = null;
                emit('amp:song-deleted', { songId: song.id });
            }
        });

        popoverInput.value = '';
        popoverInput.focus();
    });

    popoverInput.addEventListener('keydown', async (e) => {
        if (e.key !== 'Enter' || !popoverInput.value.trim() || !popoverSong) return;

        await fetch(`/api/songs/${popoverSong.id}/tags`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name: popoverInput.value.trim(), category: 'custom' }),
        });

        popoverInput.value = '';
        loadTags();
    });

    // Close popover on outside click
    document.addEventListener('click', (e) => {
        if (!popover.contains(e.target) && !popover.classList.contains('hidden')) {
            popover.classList.add('hidden');
            popoverSong = null;
        }
    });

    on('amp:songs-loaded', () => loadTags());
    on('amp:folder-selected', () => loadTags());
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
