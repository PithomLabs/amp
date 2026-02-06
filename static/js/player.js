export function initPlayer(state, emit, on) {
    const audio = new Audio();
    const btnPlay = document.getElementById('btn-play');
    const btnPrev = document.getElementById('btn-prev');
    const btnNext = document.getElementById('btn-next');
    const btnShuffle = document.getElementById('btn-shuffle');
    const seekBar = document.getElementById('seek-bar');
    const timeCurrent = document.getElementById('time-current');
    const timeTotal = document.getElementById('time-total');
    const nowPlaying = document.getElementById('now-playing');

    let isSeeking = false;

    function getPlaylist() {
        return state.filteredSongs.length > 0 ? state.filteredSongs : state.songs;
    }

    function playSong(song, index) {
        state.currentSong = song;
        state.currentIndex = index;
        audio.src = `/api/songs/${song.id}/stream`;
        audio.play();
        const artist = song.artist || 'Unknown';
        const title = song.title || song.fileName;
        nowPlaying.textContent = `${artist} — ${title}`;
        emit('amp:song-selected', { song, index });
    }

    function nextSong() {
        const list = getPlaylist();
        if (list.length === 0) return;

        if (state.shuffleMode) {
            if (state.shuffleQueue.length === 0) {
                state.shuffleQueue = [...Array(list.length).keys()];
                for (let i = state.shuffleQueue.length - 1; i > 0; i--) {
                    const j = Math.floor(Math.random() * (i + 1));
                    [state.shuffleQueue[i], state.shuffleQueue[j]] =
                        [state.shuffleQueue[j], state.shuffleQueue[i]];
                }
            }
            const idx = state.shuffleQueue.pop();
            playSong(list[idx], idx);
        } else {
            const idx = (state.currentIndex + 1) % list.length;
            playSong(list[idx], idx);
        }
    }

    function prevSong() {
        const list = getPlaylist();
        if (list.length === 0) return;
        if (audio.currentTime > 3) {
            audio.currentTime = 0;
            return;
        }
        const idx = (state.currentIndex - 1 + list.length) % list.length;
        playSong(list[idx], idx);
    }

    function formatTime(s) {
        if (isNaN(s)) return '0:00';
        const m = Math.floor(s / 60);
        const sec = Math.floor(s % 60);
        return `${m}:${sec.toString().padStart(2, '0')}`;
    }

    btnPlay.addEventListener('click', () => {
        if (audio.paused) {
            if (!audio.src && state.songs.length > 0) {
                playSong(state.songs[0], 0);
            } else {
                audio.play();
            }
        } else {
            audio.pause();
        }
    });

    btnNext.addEventListener('click', nextSong);
    btnPrev.addEventListener('click', prevSong);

    btnShuffle.addEventListener('click', () => {
        state.shuffleMode = !state.shuffleMode;
        state.shuffleQueue = [];
        btnShuffle.classList.toggle('active', state.shuffleMode);
    });

    seekBar.addEventListener('input', () => { isSeeking = true; });
    seekBar.addEventListener('change', () => {
        if (audio.duration) {
            audio.currentTime = (seekBar.value / 1000) * audio.duration;
        }
        isSeeking = false;
    });

    audio.addEventListener('timeupdate', () => {
        if (!isSeeking && audio.duration) {
            seekBar.value = (audio.currentTime / audio.duration) * 1000;
            timeCurrent.textContent = formatTime(audio.currentTime);
            emit('amp:timeupdate', { currentTime: audio.currentTime, duration: audio.duration });
        }
    });

    audio.addEventListener('loadedmetadata', () => {
        timeTotal.textContent = formatTime(audio.duration);
        seekBar.value = 0;
    });

    audio.addEventListener('play', () => btnPlay.classList.add('playing'));
    audio.addEventListener('pause', () => btnPlay.classList.remove('playing'));

    audio.addEventListener('ended', () => {
        emit('amp:song-ended');
        nextSong();
    });

    // Keyboard shortcuts
    document.addEventListener('keydown', (e) => {
        if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') return;
        switch (e.code) {
            case 'Space':
                e.preventDefault();
                btnPlay.click();
                break;
            case 'ArrowRight':
                audio.currentTime = Math.min(audio.duration || 0, audio.currentTime + 5);
                break;
            case 'ArrowLeft':
                audio.currentTime = Math.max(0, audio.currentTime - 5);
                break;
            case 'KeyN':
                nextSong();
                break;
            case 'KeyP':
                prevSong();
                break;
        }
    });

    on('amp:play-song', ({ song, index }) => playSong(song, index));
    on('amp:filter-changed', () => { state.shuffleQueue = []; });
}
