import { useState, useEffect, useCallback } from 'react';
import { api, getToken } from '../services/api';
import Sidebar from './Sidebar';
import VideoPlayer from './VideoPlayer';
import TabsPanel from './TabsPanel';

const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';

export default function AppLayout({ user, onLogout }) {
  const [accounts, setAccounts] = useState([]);
  const [sidebarOpen, setSidebarOpen] = useState(true);

  // Navigation state
  const [navLevel, setNavLevel] = useState('courses');
  const [courses, setCourses] = useState([]);
  const [courseStats, setCourseStats] = useState({});
  const [sections, setSections] = useState([]);
  const [lessons, setLessons] = useState([]);
  const [completedMap, setCompletedMap] = useState({});
  const [currentCourse, setCurrentCourse] = useState(null);
  const [currentSection, setCurrentSection] = useState(null);
  const [currentLesson, setCurrentLesson] = useState(null);
  const [sidebarLoading, setSidebarLoading] = useState(false);

  // Add Course form state
  const [showAddForm, setShowAddForm] = useState(false);
  const [newCourse, setNewCourse] = useState({ name: '', drive_folder_id: '', account_id: '', description: '' });

  // Load accounts + courses on mount
  useEffect(() => {
    loadAccounts();
    loadCourses();
  }, []);

  const loadAccounts = async () => {
    try {
      const data = await api('GET', '/accounts');
      setAccounts(data.accounts || []);
    } catch (err) {
      console.error('Failed to load accounts:', err);
    }
  };

  const loadCourses = async () => {
    setSidebarLoading(true);
    try {
      const data = await api('GET', '/courses');
      const list = data.courses || [];
      setCourses(list);
      setNavLevel('courses');
      // Load stats for each course
      loadAllCourseStats(list);
    } catch (err) {
      console.error('Failed to load courses:', err);
    } finally {
      setSidebarLoading(false);
    }
  };

  const loadAllCourseStats = async (courseList) => {
    const stats = {};
    await Promise.all(
      courseList.map(async (c) => {
        try {
          const data = await api('GET', `/courses/${c.id}/stats`);
          stats[c.id] = data;
        } catch {
          stats[c.id] = { total: 0, completed: 0, percent: 0 };
        }
      })
    );
    setCourseStats(stats);
  };

  const handleAddCourse = async (e) => {
    e.preventDefault();
    if (!newCourse.name || !newCourse.drive_folder_id || !newCourse.account_id) return;

    let folderId = newCourse.drive_folder_id.trim();
    const folderMatch = folderId.match(/folders\/([a-zA-Z0-9_-]+)/);
    if (folderMatch) folderId = folderMatch[1];

    try {
      await api('POST', '/courses', {
        name: newCourse.name,
        drive_folder_id: folderId,
        account_id: newCourse.account_id,
        description: newCourse.description,
      });
      setShowAddForm(false);
      setNewCourse({ name: '', drive_folder_id: '', account_id: '', description: '' });
      loadCourses();
    } catch (err) {
      console.error('Failed to add course:', err);
      alert('Failed to add course: ' + err.message);
    }
  };

  const handleDeleteCourse = async (courseId) => {
    if (!confirm('Delete this course?')) return;
    try {
      await api('DELETE', `/courses/${courseId}`);
      loadCourses();
      if (currentCourse?.id === courseId) {
        setCurrentCourse(null);
        setCurrentLesson(null);
      }
    } catch (err) {
      console.error('Failed to delete course:', err);
    }
  };

  const loadSections = useCallback(async (course) => {
    setCurrentCourse(course);
    setSidebarLoading(true);
    try {
      const data = await api('GET', `/courses/${course.id}/sections`);
      setSections(data.sections || []);
      setNavLevel('sections');
    } catch (err) {
      console.error('Failed to load sections:', err);
    } finally {
      setSidebarLoading(false);
    }
  }, []);

  const loadLessons = useCallback(async (section) => {
    setCurrentSection(section);
    setSidebarLoading(true);
    try {
      const data = await api('GET', `/courses/${currentCourse.id}/sections/${section.id}/lessons`);
      const lessonList = data.lessons || [];
      setLessons(lessonList);
      setNavLevel('lessons');
      // Fetch completion status for all lessons
      if (lessonList.length > 0) {
        const batchData = await api('POST', '/progress/batch', {
          file_ids: lessonList.map((l) => l.id),
        });
        setCompletedMap(batchData.progress || {});
      }
    } catch (err) {
      console.error('Failed to load lessons:', err);
    } finally {
      setSidebarLoading(false);
    }
  }, [currentCourse]);

  const playLesson = useCallback((lesson) => {
    setCurrentLesson(lesson);
  }, []);

  const goBack = useCallback(() => {
    if (navLevel === 'lessons') {
      setNavLevel('sections');
    } else if (navLevel === 'sections') {
      setNavLevel('courses');
      setCurrentCourse(null);
    }
  }, [navLevel]);

  // Mark lesson completed and update sidebar
  const onLessonCompleted = useCallback((lessonId, completed) => {
    setCompletedMap((prev) => ({ ...prev, [lessonId]: completed }));
  }, []);

  // Build stream URL for current lesson
  const streamUrl = currentLesson && currentCourse
    ? `${API_BASE}/stream/${currentLesson.id}?account_id=${currentCourse.account_id}&token=${getToken()}`
    : null;

  return (
    <div className="app-layout">
      <Sidebar
        open={sidebarOpen}
        navLevel={navLevel}
        courses={courses}
        courseStats={courseStats}
        sections={sections}
        lessons={lessons}
        completedMap={completedMap}
        currentCourse={currentCourse}
        currentSection={currentSection}
        currentLesson={currentLesson}
        loading={sidebarLoading}
        onSelectCourse={loadSections}
        onSelectSection={loadLessons}
        onSelectLesson={playLesson}
        onBack={goBack}
        onAddCourse={() => setShowAddForm(true)}
        onDeleteCourse={handleDeleteCourse}
      />

      <div className="main-content">
        {/* Top Bar */}
        <div className="top-bar">
          <div className="top-bar-left">
            <button className="btn-icon" onClick={() => setSidebarOpen(!sidebarOpen)}>
              ☰
            </button>
            {currentCourse && (
              <span style={{ fontSize: '0.85rem', color: 'var(--text-secondary)' }}>
                {currentCourse.name}
              </span>
            )}
          </div>
          <div className="top-bar-right">
            {user.avatar_url && (
              <img className="user-avatar" src={user.avatar_url} alt={user.name} />
            )}
            <button className="btn btn-ghost" onClick={onLogout}>
              Sign out
            </button>
          </div>
        </div>

        {/* Add Course Modal */}
        {showAddForm && (
          <div className="modal-overlay" onClick={() => setShowAddForm(false)}>
            <div className="modal" onClick={(e) => e.stopPropagation()}>
              <h3>Add Course</h3>
              <form onSubmit={handleAddCourse}>
                <div className="form-group">
                  <label>Course Name</label>
                  <input
                    type="text"
                    placeholder="e.g. Machine Learning Specialization"
                    value={newCourse.name}
                    onChange={(e) => setNewCourse({ ...newCourse, name: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Google Drive Folder URL or ID</label>
                  <input
                    type="text"
                    placeholder="Paste folder URL or ID"
                    value={newCourse.drive_folder_id}
                    onChange={(e) => setNewCourse({ ...newCourse, drive_folder_id: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Google Account</label>
                  <select
                    value={newCourse.account_id}
                    onChange={(e) => setNewCourse({ ...newCourse, account_id: e.target.value })}
                    required
                  >
                    <option value="">Select account…</option>
                    {accounts.map((acc) => (
                      <option key={acc.id} value={acc.id}>{acc.email}</option>
                    ))}
                  </select>
                </div>
                <div className="form-group">
                  <label>Description (optional)</label>
                  <input
                    type="text"
                    placeholder="Short description"
                    value={newCourse.description}
                    onChange={(e) => setNewCourse({ ...newCourse, description: e.target.value })}
                  />
                </div>
                <div className="form-actions">
                  <button type="button" className="btn btn-ghost" onClick={() => setShowAddForm(false)}>Cancel</button>
                  <button type="submit" className="btn btn-primary">Add Course</button>
                </div>
              </form>
            </div>
          </div>
        )}

        {/* Content */}
        {currentLesson ? (
          <div className="player-section">
            <VideoPlayer lesson={currentLesson} streamUrl={streamUrl} />
            <div className="lesson-info">
              <div>
                <h3>{currentLesson.name}</h3>
                <div className="breadcrumb">
                  {currentCourse?.name} / {currentSection?.name}
                </div>
              </div>
              <ProgressCheckbox
                lessonId={currentLesson.id}
                accountId={currentCourse?.account_id}
                initialCompleted={completedMap[currentLesson.id] || false}
                onToggle={onLessonCompleted}
              />
            </div>
            <TabsPanel
              lessonId={currentLesson.id}
              accountId={currentCourse?.account_id}
            />
          </div>
        ) : (
          <Dashboard courses={courses} courseStats={courseStats} />
        )}
      </div>
    </div>
  );
}

// Dashboard component
function Dashboard({ courses, courseStats }) {
  if (courses.length === 0) {
    return (
      <div className="welcome-panel">
        <div className="icon">🎓</div>
        <h2>Welcome to CourseVault</h2>
        <p>Click "+ Add Course" to get started</p>
      </div>
    );
  }

  return (
    <div className="dashboard">
      <h2>My Courses</h2>
      <div className="dashboard-grid">
        {courses.map((course) => {
          const stats = courseStats[course.id] || { total: 0, completed: 0, percent: 0 };
          return (
            <div key={course.id} className="course-card">
              <div className="course-card-header">
                <span className="course-card-icon">📚</span>
                <h3>{course.name}</h3>
              </div>
              {course.description && (
                <p className="course-card-desc">{course.description}</p>
              )}
              <div className="course-card-account">{course.account_email}</div>
              <div className="course-card-progress">
                <div className="progress-bar">
                  <div className="progress-fill" style={{ width: `${stats.percent}%` }} />
                </div>
                <div className="progress-label">
                  {stats.completed}/{stats.total} lessons • {stats.percent}%
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}

// Progress checkbox component
function ProgressCheckbox({ lessonId, accountId, initialCompleted, onToggle }) {
  const [completed, setCompleted] = useState(initialCompleted);

  useEffect(() => {
    setCompleted(initialCompleted);
  }, [initialCompleted, lessonId]);

  const toggle = async () => {
    const next = !completed;
    setCompleted(next);
    onToggle(lessonId, next);
    try {
      await api('PUT', `/progress/${lessonId}`, {
        account_id: accountId,
        position_seconds: 0,
        completed: next,
      });
    } catch (err) {
      setCompleted(!next);
      onToggle(lessonId, !next);
      console.error('Failed to update progress:', err);
    }
  };

  return (
    <label className="checkbox-row">
      <input type="checkbox" checked={completed} onChange={toggle} />
      Completed
    </label>
  );
}
