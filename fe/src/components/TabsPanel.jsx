import { useState, useEffect, useCallback } from 'react';
import { api } from '../services/api';

export default function TabsPanel({ lessonId, accountId }) {
  const [activeTab, setActiveTab] = useState('notes');

  return (
    <div className="tabs-container">
      <div className="tab-buttons">
        <button
          className={`tab-btn${activeTab === 'notes' ? ' active' : ''}`}
          onClick={() => setActiveTab('notes')}
        >
          Notes
        </button>
        <button
          className={`tab-btn${activeTab === 'bookmarks' ? ' active' : ''}`}
          onClick={() => setActiveTab('bookmarks')}
        >
          Bookmarks
        </button>
      </div>

      <div className="tab-content">
        {activeTab === 'notes' ? (
          <NotesPanel lessonId={lessonId} accountId={accountId} />
        ) : (
          <BookmarksPanel lessonId={lessonId} accountId={accountId} />
        )}
      </div>
    </div>
  );
}

// ---------- Notes ----------
function NotesPanel({ lessonId, accountId }) {
  const [notes, setNotes] = useState([]);
  const [input, setInput] = useState('');

  const loadNotes = useCallback(async () => {
    try {
      const data = await api('GET', `/notes?drive_file_id=${lessonId}`);
      setNotes(data.notes || []);
    } catch (err) {
      console.error('Failed to load notes:', err);
    }
  }, [lessonId]);

  useEffect(() => {
    loadNotes();
  }, [loadNotes]);

  const createNote = async () => {
    const content = input.trim();
    if (!content) return;
    try {
      await api('POST', '/notes', {
        account_id: accountId,
        drive_file_id: lessonId,
        timestamp_seconds: 0,
        content,
      });
      setInput('');
      loadNotes();
    } catch (err) {
      console.error('Failed to create note:', err);
    }
  };

  const deleteNote = async (noteId) => {
    try {
      await api('DELETE', `/notes/${noteId}`);
      loadNotes();
    } catch (err) {
      console.error('Failed to delete note:', err);
    }
  };

  const handleKeyDown = (e) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      createNote();
    }
  };

  return (
    <>
      <div className="input-row">
        <input
          placeholder="Add a note…"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
        />
        <button className="btn btn-primary" onClick={createNote}>Add</button>
      </div>

      {notes.length === 0 ? (
        <div className="sidebar-empty">No notes yet</div>
      ) : (
        notes.map((note) => (
          <div key={note.id} className="item-card">
            <div className="timestamp">{formatTime(note.timestamp_seconds)}</div>
            <div className="body">{note.content}</div>
            <div className="actions">
              <button className="btn btn-danger" onClick={() => deleteNote(note.id)}>
                Delete
              </button>
            </div>
          </div>
        ))
      )}
    </>
  );
}

// ---------- Bookmarks ----------
function BookmarksPanel({ lessonId, accountId }) {
  const [bookmarks, setBookmarks] = useState([]);
  const [input, setInput] = useState('');

  const loadBookmarks = useCallback(async () => {
    try {
      const data = await api('GET', `/bookmarks?drive_file_id=${lessonId}`);
      setBookmarks(data.bookmarks || []);
    } catch (err) {
      console.error('Failed to load bookmarks:', err);
    }
  }, [lessonId]);

  useEffect(() => {
    loadBookmarks();
  }, [loadBookmarks]);

  const createBookmark = async () => {
    const title = input.trim();
    if (!title) return;
    try {
      await api('POST', '/bookmarks', {
        account_id: accountId,
        drive_file_id: lessonId,
        title,
        timestamp_seconds: 0,
      });
      setInput('');
      loadBookmarks();
    } catch (err) {
      console.error('Failed to create bookmark:', err);
    }
  };

  const deleteBookmark = async (id) => {
    try {
      await api('DELETE', `/bookmarks/${id}`);
      loadBookmarks();
    } catch (err) {
      console.error('Failed to delete bookmark:', err);
    }
  };

  const handleKeyDown = (e) => {
    if (e.key === 'Enter') {
      e.preventDefault();
      createBookmark();
    }
  };

  return (
    <>
      <div className="input-row">
        <input
          placeholder="Add a bookmark…"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
        />
        <button className="btn btn-primary" onClick={createBookmark}>Add</button>
      </div>

      {bookmarks.length === 0 ? (
        <div className="sidebar-empty">No bookmarks yet</div>
      ) : (
        bookmarks.map((bm) => (
          <div key={bm.id} className="item-card">
            <div className="timestamp">{formatTime(bm.timestamp_seconds)}</div>
            <div className="body">{bm.title}</div>
            <div className="actions">
              <button className="btn btn-danger" onClick={() => deleteBookmark(bm.id)}>
                Delete
              </button>
            </div>
          </div>
        ))
      )}
    </>
  );
}

// ---------- Helper ----------
function formatTime(seconds) {
  const m = Math.floor(seconds / 60);
  const s = seconds % 60;
  return `${m}:${String(s).padStart(2, '0')}`;
}
