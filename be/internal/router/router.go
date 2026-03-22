package router

import (
	"github.com/gin-gonic/gin"
	"github.com/stevenvo/coursevault/be/internal/handler"
	"github.com/stevenvo/coursevault/be/internal/middleware"
	"github.com/stevenvo/coursevault/be/internal/service"
)

// Setup registers all routes and middleware on the Gin engine.
func Setup(
	r *gin.Engine,
	auth *service.Auth,
	authHandler *handler.AuthHandler,
	courseHandler *handler.CourseHandler,
	accountHandler *handler.AccountHandler,
	progressHandler *handler.ProgressHandler,
	noteHandler *handler.NoteHandler,
	bookmarkHandler *handler.BookmarkHandler,
	corsOrigin string,
) {
	// Global middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(corsOrigin))

	api := r.Group("/api")
	{
		// Health check (no auth)
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		// Auth (no JWT required)
		api.POST("/auth/google", authHandler.GoogleAuth)

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.JWTAuth(auth))
		{
			// Accounts
			protected.GET("/accounts", accountHandler.ListAccounts)
			protected.DELETE("/accounts/:id", accountHandler.DeleteAccount)

			// Courses / Sections / Lessons
			protected.GET("/courses", courseHandler.GetCourses)
			protected.GET("/courses/:id/sections", courseHandler.GetSections)
			protected.GET("/courses/:id/sections/:sectionId/lessons", courseHandler.GetLessons)
			protected.GET("/lessons/:id/embed", courseHandler.GetEmbedURL)

			// Progress
			protected.GET("/progress/:lessonId", progressHandler.GetProgress)
			protected.PUT("/progress/:lessonId", progressHandler.UpdateProgress)

			// Notes
			protected.GET("/notes", noteHandler.ListNotes)
			protected.POST("/notes", noteHandler.CreateNote)
			protected.PUT("/notes/:id", noteHandler.UpdateNote)
			protected.DELETE("/notes/:id", noteHandler.DeleteNote)

			// Bookmarks
			protected.GET("/bookmarks", bookmarkHandler.ListBookmarks)
			protected.POST("/bookmarks", bookmarkHandler.CreateBookmark)
			protected.DELETE("/bookmarks/:id", bookmarkHandler.DeleteBookmark)
		}
	}
}
