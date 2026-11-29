package router

import (
	"net/http"

	"taskflow/internal/handler"
	"taskflow/internal/middleware"
	"taskflow/internal/response"
	"taskflow/internal/security"

	"github.com/gin-gonic/gin"
)

func New(
	authHandler *handler.AuthHandler,
	projectHandler *handler.ProjectHandler,
	taskHandler *handler.TaskHandler,
	jwtManager *security.JWTManager,
) *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())

	r.SetTrustedProxies(nil)

	r.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	api := r.Group("/api/v1")

	auth := api.Group("/auth")

	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	protected := api.Group("")

	protected.Use(
		middleware.Auth(jwtManager),
	)

	{
		protected.GET("/auth/me", authHandler.Me)

		projects := protected.Group("/projects")

		{
			projects.POST("", projectHandler.Create)
			projects.GET("", projectHandler.List)

			projects.GET("/:id", projectHandler.Get)
			projects.PATCH("/:id", projectHandler.Update)
			projects.DELETE("/:id", projectHandler.Delete)

			projects.POST(
				"/:id/members",
				projectHandler.AddMember,
			)

			projects.POST(
				"/:id/tasks",
				taskHandler.Create,
			)

			projects.GET(
				"/:id/tasks",
				taskHandler.List,
			)
		}

		tasks := protected.Group("/tasks")

		{
			tasks.GET("/:id", taskHandler.Get)
			tasks.PATCH("/:id", taskHandler.Update)
			tasks.DELETE("/:id", taskHandler.Delete)

			tasks.POST(
				"/:id/assignees",
				taskHandler.Assign,
			)

			tasks.POST(
				"/:id/comments",
				taskHandler.AddComment,
			)
		}
	}

	r.NoRoute(func(c *gin.Context) {
		response.Fail(
			c,
			http.StatusNotFound,
			"ROUTE_NOT_FOUND",
			"Endpoint not found",
		)
	})

	return r
}
