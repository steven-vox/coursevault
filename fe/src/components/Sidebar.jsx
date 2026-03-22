export default function Sidebar({
  open,
  navLevel,
  courses,
  courseStats = {},
  sections,
  lessons,
  completedMap = {},
  currentCourse,
  currentSection,
  currentLesson,
  loading,
  onSelectCourse,
  onSelectSection,
  onSelectLesson,
  onBack,
  onAddCourse,
  onDeleteCourse,
}) {
  if (!open) return null;

  let title = 'Courses';
  let showBack = false;
  let items = [];

  if (navLevel === 'courses') {
    title = 'My Courses';
    items = courses.map((c) => {
      const stats = courseStats[c.id];
      return {
        id: c.id,
        icon: '📚',
        text: c.name,
        subtitle: stats ? `${stats.completed}/${stats.total} • ${stats.percent}%` : c.account_email,
        onClick: () => onSelectCourse(c),
        onDelete: () => onDeleteCourse(c.id),
      };
    });
  } else if (navLevel === 'sections') {
    title = currentCourse?.name || 'Sections';
    showBack = true;
    items = sections.map((s) => ({
      id: s.id,
      icon: '📂',
      text: s.name,
      onClick: () => onSelectSection(s),
    }));
  } else if (navLevel === 'lessons') {
    title = currentSection?.name || 'Lessons';
    showBack = true;
    items = lessons.map((l) => {
      const done = completedMap[l.id];
      return {
        id: l.id,
        icon: done ? '✅' : '▶',
        text: l.name,
        active: currentLesson?.id === l.id,
        completed: done,
        onClick: () => onSelectLesson(l),
      };
    });
  }

  return (
    <div className="sidebar">
      <div className="sidebar-header">
        {showBack && (
          <button className="btn-icon" onClick={onBack}>←</button>
        )}
        <span className="sidebar-title">{title}</span>
      </div>

      {loading ? (
        <div className="loading"><div className="spinner" /> Loading…</div>
      ) : items.length === 0 ? (
        <div className="sidebar-empty">
          {navLevel === 'courses' ? 'No courses yet' : 'No items found'}
        </div>
      ) : (
        <ul className="sidebar-list">
          {items.map((item) => (
            <li
              key={item.id}
              className={`sidebar-item${item.active ? ' active' : ''}${item.completed ? ' completed' : ''}`}
              onClick={item.onClick}
            >
              <span className="item-icon">{item.icon}</span>
              <div className="item-content">
                <span className="item-text">{item.text}</span>
                {item.subtitle && (
                  <span className="item-subtitle">{item.subtitle}</span>
                )}
              </div>
              {item.onDelete && (
                <button
                  className="btn-icon btn-delete"
                  onClick={(e) => { e.stopPropagation(); item.onDelete(); }}
                  title="Delete course"
                >
                  ✕
                </button>
              )}
            </li>
          ))}
        </ul>
      )}

      {navLevel === 'courses' && (
        <button className="btn btn-primary add-course-btn" onClick={onAddCourse}>
          + Add Course
        </button>
      )}
    </div>
  );
}
