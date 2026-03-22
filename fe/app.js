// ============================================================
// CourseVault — Frontend Application
// Vanilla JS, no framework, no localStorage
// ============================================================

const API_BASE = 'http://localhost:8080/api';

// Replace with your Google Client ID
const GOOGLE_CLIENT_ID = ''; // Set via window.__GOOGLE_CLIENT_ID or hardcode

const app = {
    // ---------- State (in-memory only) ----------
    token: null,
    user: null,
    accounts: [],
    currentAccountId: null,
    courses: [],
    sections: [],
    lessons: [],
    currentCourse: null,
    currentSection: null,
    currentLesson: null,
    navLevel: 'courses', // 'courses' | 'sections' | 'lessons'

    // ---------- Initialization ----------
    init() {
        // Google Identity Services will call this on load
        if (typeof google !== 'undefined' && google.accounts) {
            this.initGoogleAuth();
        } else {
            // Wait for the script to load
            window.addEventListener('load', () => this.initGoogleAuth());
        }
    },

    initGoogleAuth() {
        const clientId = window.__GOOGLE_CLIENT_ID || GOOGLE_CLIENT_ID;
        if (!clientId) {
            console.warn('GOOGLE_CLIENT_ID not set. Google Sign-In will not work.');
            return;
        }

        this.tokenClient = google.accounts.oauth2.initTokenClient({
            client_id: clientId,
            scope: 'openid email profile https://www.googleapis.com/auth/drive.readonly',
            callback: (response) => this.handleGoogleResponse(response),
        });
    },

    // ---------- Auth ----------
    signIn() {
        if (this.tokenClient) {
            this.tokenClient.requestAccessToken();
        } else {
            console.error('Google auth not initialized');
        }
    },

    async handleGoogleResponse(response) {
        if (response.error) {
            console.error('Google auth error:', response.error);
            return;
        }

        // Get the ID token by decoding user info
        const accessToken = response.access_token;

        // Fetch user info to get the id_token equivalent
        // In GIS, we need to use the access token to get user info
        try {
            const userInfo = await fetch('https://www.googleapis.com/oauth2/v3/userinfo', {
                headers: { 'Authorization': `Bearer ${accessToken}` }
            }).then(r => r.json());

            // Exchange with our backend
            const res = await this.api('POST', '/auth/google', {
                id_token: accessToken, // Backend will verify
                access_token: accessToken,
            });

            this.token = res.token;
            this.user = res.user;

            // Show app
            this.showApp();
            await this.loadAccounts();
        } catch (err) {
            console.error('Auth failed:', err);
            alert('Authentication failed. Please try again.');
        }
    },

    signOut() {
        this.token = null;
        this.user = null;
        this.accounts = [];
        this.currentAccountId = null;
        this.courses = [];
        this.sections = [];
        this.lessons = [];
        this.currentCourse = null;
        this.currentSection = null;
        this.currentLesson = null;
        this.navLevel = 'courses';

        document.getElementById('auth-screen').style.display = '';
        document.getElementById('app-screen').style.display = 'none';

        if (typeof google !== 'undefined' && google.accounts) {
            google.accounts.oauth2.revoke(this.token);
        }
    },

    showApp() {
        document.getElementById('auth-screen').style.display = 'none';
        document.getElementById('app-screen').style.display = '';

        if (this.user) {
            const avatarEl = document.getElementById('user-avatar');
            if (this.user.avatar_url) {
                avatarEl.src = this.user.avatar_url;
                avatarEl.style.display = '';
            } else {
                avatarEl.style.display = 'none';
            }
        }
    },

    // ---------- API Helper ----------
    async api(method, path, body = null) {
        const opts = {
            method,
            headers: { 'Content-Type': 'application/json' },
        };

        if (this.token) {
            opts.headers['Authorization'] = `Bearer ${this.token}`;
        }

        if (body) {
            opts.body = JSON.stringify(body);
        }

        const res = await fetch(`${API_BASE}${path}`, opts);
        const data = await res.json();

        if (!res.ok) {
            throw new Error(data.error || `API error ${res.status}`);
        }

        return data;
    },

    // ---------- Accounts ----------
    async loadAccounts() {
        try {
            const data = await this.api('GET', '/accounts');
            this.accounts = data.accounts || [];
            this.renderAccountSelector();

            if (this.accounts.length > 0 && !this.currentAccountId) {
                this.switchAccount(this.accounts[0].id);
            }
        } catch (err) {
            console.error('Failed to load accounts:', err);
        }
    },

    renderAccountSelector() {
        const select = document.getElementById('account-selector');
        select.innerHTML = '<option value="">Select account…</option>';
        this.accounts.forEach(acc => {
            const opt = document.createElement('option');
            opt.value = acc.id;
            opt.textContent = acc.email;
            if (acc.id === this.currentAccountId) opt.selected = true;
            select.appendChild(opt);
        });
    },

    async switchAccount(accountId) {
        if (!accountId) return;
        this.currentAccountId = accountId;
        this.navLevel = 'courses';
        this.currentCourse = null;
        this.currentSection = null;
        this.currentLesson = null;
        await this.loadCourses();
    },

    // ---------- Courses ----------
    async loadCourses() {
        this.showSidebarLoading();
        try {
            const data = await this.api('GET', `/courses?account_id=${this.currentAccountId}`);
            this.courses = data.courses || [];
            this.navLevel = 'courses';
            this.renderSidebar();
        } catch (err) {
            console.error('Failed to load courses:', err);
            this.showSidebarError('Failed to load courses');
        }
    },

    // ---------- Sections ----------
    async loadSections(course) {
        this.currentCourse = course;
        this.showSidebarLoading();
        try {
            const data = await this.api('GET', `/courses/${course.id}/sections?account_id=${this.currentAccountId}`);
            this.sections = data.sections || [];
            this.navLevel = 'sections';
            this.renderSidebar();
        } catch (err) {
            console.error('Failed to load sections:', err);
            this.showSidebarError('Failed to load sections');
        }
    },

    // ---------- Lessons ----------
    async loadLessons(section) {
        this.currentSection = section;
        this.showSidebarLoading();
        try {
            const data = await this.api('GET', `/courses/${this.currentCourse.id}/sections/${section.id}/lessons?account_id=${this.currentAccountId}`);
            this.lessons = data.lessons || [];
            this.navLevel = 'lessons';
            this.renderSidebar();
        } catch (err) {
            console.error('Failed to load lessons:', err);
            this.showSidebarError('Failed to load lessons');
        }
    },

    // ---------- Sidebar Rendering ----------
    renderSidebar() {
        const list = document.getElementById('sidebar-list');
        const title = document.getElementById('sidebar-title');
        const backBtn = document.getElementById('sidebar-back');

        list.innerHTML = '';

        if (this.navLevel === 'courses') {
            title.textContent = 'Courses';
            backBtn.style.display = 'none';

            if (this.courses.length === 0) {
                list.innerHTML = '<div class="sidebar-empty">No course folders found in this Drive</div>';
                return;
            }

            this.courses.forEach(course => {
                const el = this.createSidebarItem(course.name, '📁', () => this.loadSections(course));
                list.appendChild(el);
            });

        } else if (this.navLevel === 'sections') {
            title.textContent = this.currentCourse.name;
            backBtn.style.display = '';

            if (this.sections.length === 0) {
                list.innerHTML = '<div class="sidebar-empty">No sections found in this course</div>';
                return;
            }

            this.sections.forEach(section => {
                const el = this.createSidebarItem(section.name, '📂', () => this.loadLessons(section));
                list.appendChild(el);
            });

        } else if (this.navLevel === 'lessons') {
            title.textContent = this.currentSection.name;
            backBtn.style.display = '';

            if (this.lessons.length === 0) {
                list.innerHTML = '<div class="sidebar-empty">No video files found in this section</div>';
                return;
            }

            this.lessons.forEach(lesson => {
                const isActive = this.currentLesson && this.currentLesson.id === lesson.id;
                const el = this.createSidebarItem(lesson.name, '▶', () => this.playLesson(lesson), isActive);
                list.appendChild(el);
            });
        }
    },

    createSidebarItem(text, icon, onClick, active = false) {
        const div = document.createElement('div');
        div.className = `sidebar-item${active ? ' active' : ''}`;
        div.innerHTML = `
            <div class="item-icon">${icon}</div>
            <div class="item-text">${this.escapeHtml(text)}</div>
        `;
        div.addEventListener('click', onClick);
        return div;
    },

    showSidebarLoading() {
        document.getElementById('sidebar-list').innerHTML = `
            <div class="loading-state"><div class="spinner"></div> Loading…</div>
        `;
    },

    showSidebarError(msg) {
        document.getElementById('sidebar-list').innerHTML = `
            <div class="sidebar-empty">${this.escapeHtml(msg)}</div>
        `;
    },

    goBack() {
        if (this.navLevel === 'lessons') {
            this.navLevel = 'sections';
            this.renderSidebar();
        } else if (this.navLevel === 'sections') {
            this.navLevel = 'courses';
            this.currentCourse = null;
            this.renderSidebar();
        }
    },

    toggleSidebar() {
        document.getElementById('sidebar').classList.toggle('collapsed');
    },

    // ---------- Video Player ----------
    async playLesson(lesson) {
        this.currentLesson = lesson;
        this.renderSidebar(); // Update active state

        // Show player, hide welcome
        document.getElementById('welcome-panel').style.display = 'none';
        document.getElementById('player-panel').style.display = '';

        // Set video
        document.getElementById('video-iframe').src = lesson.embed_url;
        document.getElementById('lesson-title').textContent = lesson.name;
        document.getElementById('lesson-course-name').textContent = this.currentCourse?.name || '';
        document.getElementById('lesson-section-name').textContent = this.currentSection?.name || '';

        // Load progress
        await this.loadProgress(lesson.id);

        // Load notes & bookmarks
        await Promise.all([
            this.loadNotes(lesson.id),
            this.loadBookmarks(lesson.id),
        ]);
    },

    // ---------- Progress ----------
    async loadProgress(lessonId) {
        try {
            const data = await this.api('GET', `/progress/${lessonId}`);
            document.getElementById('completed-checkbox').checked = data.completed || false;
            const fill = data.completed ? 100 : 0;
            document.getElementById('progress-fill').style.width = `${fill}%`;
        } catch (err) {
            console.error('Failed to load progress:', err);
        }
    },

    async toggleCompleted() {
        if (!this.currentLesson) return;
        const completed = document.getElementById('completed-checkbox').checked;

        try {
            await this.api('PUT', `/progress/${this.currentLesson.id}`, {
                account_id: this.currentAccountId,
                position_seconds: 0,
                completed,
            });
            document.getElementById('progress-fill').style.width = completed ? '100%' : '0%';
        } catch (err) {
            console.error('Failed to update progress:', err);
        }
    },

    // ---------- Notes ----------
    async loadNotes(lessonId) {
        try {
            const data = await this.api('GET', `/notes?drive_file_id=${lessonId}`);
            this.renderNotes(data.notes || []);
        } catch (err) {
            console.error('Failed to load notes:', err);
        }
    },

    renderNotes(notes) {
        const list = document.getElementById('notes-list');
        list.innerHTML = '';

        if (notes.length === 0) {
            list.innerHTML = '<div class="sidebar-empty">No notes yet</div>';
            return;
        }

        notes.forEach(note => {
            const card = document.createElement('div');
            card.className = 'item-card';
            card.innerHTML = `
                <div class="item-timestamp">${this.formatTime(note.timestamp_seconds)}</div>
                <div class="item-body">${this.escapeHtml(note.content)}</div>
                <div class="item-actions">
                    <button class="btn btn-danger" onclick="app.deleteNote('${note.id}')">Delete</button>
                </div>
            `;
            list.appendChild(card);
        });
    },

    async createNote() {
        if (!this.currentLesson) return;
        const input = document.getElementById('note-input');
        const content = input.value.trim();
        if (!content) return;

        try {
            await this.api('POST', '/notes', {
                account_id: this.currentAccountId,
                drive_file_id: this.currentLesson.id,
                timestamp_seconds: 0,
                content,
            });
            input.value = '';
            await this.loadNotes(this.currentLesson.id);
        } catch (err) {
            console.error('Failed to create note:', err);
        }
    },

    async deleteNote(noteId) {
        try {
            await this.api('DELETE', `/notes/${noteId}`);
            await this.loadNotes(this.currentLesson.id);
        } catch (err) {
            console.error('Failed to delete note:', err);
        }
    },

    // ---------- Bookmarks ----------
    async loadBookmarks(lessonId) {
        try {
            const data = await this.api('GET', `/bookmarks?drive_file_id=${lessonId}`);
            this.renderBookmarks(data.bookmarks || []);
        } catch (err) {
            console.error('Failed to load bookmarks:', err);
        }
    },

    renderBookmarks(bookmarks) {
        const list = document.getElementById('bookmarks-list');
        list.innerHTML = '';

        if (bookmarks.length === 0) {
            list.innerHTML = '<div class="sidebar-empty">No bookmarks yet</div>';
            return;
        }

        bookmarks.forEach(bm => {
            const card = document.createElement('div');
            card.className = 'item-card';
            card.innerHTML = `
                <div class="item-timestamp">${this.formatTime(bm.timestamp_seconds)}</div>
                <div class="item-body">${this.escapeHtml(bm.title)}</div>
                <div class="item-actions">
                    <button class="btn btn-danger" onclick="app.deleteBookmark('${bm.id}')">Delete</button>
                </div>
            `;
            list.appendChild(card);
        });
    },

    async createBookmark() {
        if (!this.currentLesson) return;
        const input = document.getElementById('bookmark-title-input');
        const title = input.value.trim();
        if (!title) return;

        try {
            await this.api('POST', '/bookmarks', {
                account_id: this.currentAccountId,
                drive_file_id: this.currentLesson.id,
                title,
                timestamp_seconds: 0,
            });
            input.value = '';
            await this.loadBookmarks(this.currentLesson.id);
        } catch (err) {
            console.error('Failed to create bookmark:', err);
        }
    },

    async deleteBookmark(bookmarkId) {
        try {
            await this.api('DELETE', `/bookmarks/${bookmarkId}`);
            await this.loadBookmarks(this.currentLesson.id);
        } catch (err) {
            console.error('Failed to delete bookmark:', err);
        }
    },

    // ---------- Tabs ----------
    switchTab(tab) {
        document.querySelectorAll('.tab').forEach(t => {
            t.classList.toggle('active', t.dataset.tab === tab);
        });
        document.getElementById('notes-panel').style.display = tab === 'notes' ? '' : 'none';
        document.getElementById('bookmarks-panel').style.display = tab === 'bookmarks' ? '' : 'none';
    },

    // ---------- Helpers ----------
    formatTime(seconds) {
        const m = Math.floor(seconds / 60);
        const s = seconds % 60;
        return `${m}:${String(s).padStart(2, '0')}`;
    },

    escapeHtml(str) {
        const d = document.createElement('div');
        d.textContent = str;
        return d.innerHTML;
    },
};

// Boot
app.init();
