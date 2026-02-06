export function initFolder(state, emit, on) {
    const modal = document.getElementById('folder-modal');
    const folderBtn = document.getElementById('folder-btn');
    const folderList = document.getElementById('folder-list');
    const breadcrumbs = document.getElementById('folder-breadcrumbs');
    const selectBtn = document.getElementById('folder-select-btn');
    const closeBtn = modal.querySelector('.modal-close');
    const backdrop = modal.querySelector('.modal-backdrop');

    let currentPath = '';

    function openModal() {
        modal.classList.remove('hidden');
        browseTo(currentPath || '/');
    }

    function closeModal() {
        modal.classList.add('hidden');
    }

    async function browseTo(path) {
        currentPath = path;

        try {
            const resp = await fetch(`/api/folders/browse?path=${encodeURIComponent(path)}`);
            if (!resp.ok) throw new Error('Failed to browse');
            const entries = await resp.json();

            // Breadcrumbs
            const parts = path.split('/').filter(Boolean);
            breadcrumbs.innerHTML =
                `<span class="crumb" data-path="/">/</span>` +
                parts.map((p, i) => {
                    const full = '/' + parts.slice(0, i + 1).join('/');
                    return `<span class="crumb-sep">/</span><span class="crumb" data-path="${full}">${escapeHtml(p)}</span>`;
                }).join('');

            breadcrumbs.querySelectorAll('.crumb').forEach(c => {
                c.addEventListener('click', () => browseTo(c.dataset.path));
            });

            // Folder list
            folderList.innerHTML = '';

            if (path !== '/') {
                const parent = path.substring(0, path.lastIndexOf('/')) || '/';
                const upLi = document.createElement('li');
                upLi.className = 'folder-item';
                upLi.innerHTML = '<span class="folder-icon">..</span>';
                upLi.addEventListener('click', () => browseTo(parent));
                folderList.appendChild(upLi);
            }

            (entries || []).forEach(entry => {
                const li = document.createElement('li');
                li.className = 'folder-item';
                li.innerHTML = `<span class="folder-icon">&#128193;</span> ${escapeHtml(entry.name)}`;
                li.addEventListener('click', () => browseTo(entry.path));
                folderList.appendChild(li);
            });
        } catch (err) {
            console.error('browseTo:', err);
            folderList.innerHTML = '<li class="folder-item">Error loading directory</li>';
        }
    }

    selectBtn.addEventListener('click', async () => {
        selectBtn.textContent = 'Scanning...';
        selectBtn.disabled = true;

        try {
            const resp = await fetch('/api/folders/select', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ path: currentPath }),
            });

            if (!resp.ok) throw new Error('Scan failed');
            const result = await resp.json();
            closeModal();
            emit('amp:folder-selected', { path: currentPath, songCount: result.songCount });
        } catch (err) {
            console.error('selectFolder:', err);
        } finally {
            selectBtn.textContent = 'Select This Folder';
            selectBtn.disabled = false;
        }
    });

    folderBtn.addEventListener('click', openModal);
    closeBtn.addEventListener('click', closeModal);
    backdrop.addEventListener('click', closeModal);

    // Close on Escape
    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape' && !modal.classList.contains('hidden')) {
            closeModal();
        }
    });

    // Auto-load last folder
    fetch('/api/settings/last-folder')
        .then(r => r.ok ? r.json() : Promise.reject())
        .then(({ path }) => {
            currentPath = path;
            selectBtn.textContent = 'Scanning...';
            selectBtn.disabled = true;
            return fetch('/api/folders/select', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ path }),
            });
        })
        .then(r => r.ok ? r.json() : Promise.reject())
        .then(result => {
            emit('amp:folder-selected', { path: currentPath, songCount: result.songCount });
        })
        .catch(() => {}) // No saved folder, user picks manually
        .finally(() => {
            selectBtn.textContent = 'Select This Folder';
            selectBtn.disabled = false;
        });
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
