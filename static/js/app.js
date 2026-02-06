import { initPlayer } from './player.js';
import { initPlaylist } from './playlist.js';
import { initLyrics } from './lyrics.js';
import { initTags } from './tags.js';
import { initFolder } from './folder.js';

const state = {
    songs: [],
    filteredSongs: [],
    currentSong: null,
    currentIndex: -1,
    activeTags: new Set(),
    shuffleMode: false,
    shuffleQueue: [],
    theme: localStorage.getItem('amp-theme') ||
        (window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'),
};

function emit(name, detail) {
    document.dispatchEvent(new CustomEvent(name, { detail }));
}

function on(name, handler) {
    document.addEventListener(name, (e) => handler(e.detail));
}

function initTheme() {
    document.documentElement.setAttribute('data-theme', state.theme);
    const toggle = document.getElementById('theme-toggle');
    if (toggle) {
        toggle.addEventListener('click', () => {
            state.theme = state.theme === 'dark' ? 'light' : 'dark';
            document.documentElement.setAttribute('data-theme', state.theme);
            localStorage.setItem('amp-theme', state.theme);
        });
    }
}

function initResizer() {
    const divider = document.getElementById('divider');
    const lyricsPanel = document.getElementById('lyrics-panel');
    const container = document.querySelector('.split-container');
    let isResizing = false;

    function onMove(clientX) {
        if (!isResizing) return;
        const rect = container.getBoundingClientRect();
        const offset = clientX - rect.left;
        const min = 200;
        const max = rect.width * 0.8;
        const clamped = Math.max(min, Math.min(max, offset));
        const pct = (clamped / rect.width) * 100;
        lyricsPanel.style.flex = `0 0 ${pct}%`;
    }

    divider.addEventListener('mousedown', (e) => {
        isResizing = true;
        divider.classList.add('active');
        document.body.style.cursor = 'col-resize';
        document.body.style.userSelect = 'none';
        e.preventDefault();
    });

    document.addEventListener('mousemove', (e) => onMove(e.clientX));

    document.addEventListener('mouseup', () => {
        if (isResizing) {
            isResizing = false;
            divider.classList.remove('active');
            document.body.style.cursor = '';
            document.body.style.userSelect = '';
        }
    });

    divider.addEventListener('touchstart', () => {
        isResizing = true;
        divider.classList.add('active');
    });
    document.addEventListener('touchmove', (e) => {
        if (isResizing) onMove(e.touches[0].clientX);
    });
    document.addEventListener('touchend', () => {
        isResizing = false;
        divider.classList.remove('active');
    });
}

document.addEventListener('DOMContentLoaded', () => {
    initTheme();
    initResizer();
    initFolder(state, emit, on);
    initPlayer(state, emit, on);
    initPlaylist(state, emit, on);
    initLyrics(state, emit, on);
    initTags(state, emit, on);
});

export { state, emit, on };
