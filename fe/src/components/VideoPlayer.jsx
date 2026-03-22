export default function VideoPlayer({ lesson, streamUrl }) {
  if (!lesson || !streamUrl) return null;

  return (
    <div className="video-container">
      <video
        key={lesson.id}
        controls
        autoPlay
        style={{ width: '100%', height: '100%', position: 'absolute', top: 0, left: 0, background: '#000' }}
      >
        <source src={streamUrl} type={lesson.mime_type || 'video/mp4'} />
        Your browser does not support the video tag.
      </video>
    </div>
  );
}
