package router

import (
	"net/http"

	"taskflow/internal/dto"
	"taskflow/internal/handler"
	"taskflow/internal/middleware"
	"taskflow/internal/model"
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

	spec := newOpenAPI(r)
	health := documentedRoutes{group: &r.RouterGroup, spec: spec, tag: "Health"}
	registerEndpoint[noBody, healthResponse](health, http.MethodGet, "/health", "get-health", "Check service health",
		http.StatusOK, func(c *gin.Context) {
			response.Success(c, http.StatusOK, healthResponse{Status: "ok"})
		})

	api := r.Group("/api/v1")
	protected := api.Group("", middleware.Auth(jwtManager))
	auth := documentedRoutes{group: api.Group("/auth"), spec: spec, tag: "Authentication"}
	account := documentedRoutes{group: protected.Group("/auth"), spec: spec, tag: "Authentication", bearer: true}
	projects := documentedRoutes{group: protected.Group("/projects"), spec: spec, tag: "Projects", bearer: true}
	projectTasks := documentedRoutes{group: projects.group, spec: spec, tag: "Tasks", bearer: true}
	tasks := documentedRoutes{group: protected.Group("/tasks"), spec: spec, tag: "Tasks", bearer: true}

	registerEndpoint[dto.RegisterRequest, dto.UserResponse](auth, http.MethodPost, "/register", "register-user", "Register an account",
		http.StatusCreated, authHandler.Register, http.StatusConflict)
	registerEndpoint[dto.LoginRequest, dto.AuthResponse](auth, http.MethodPost, "/login", "login", "Sign in and obtain an access token",
		http.StatusOK, authHandler.Login, http.StatusUnauthorized)
	registerEndpoint[noBody, dto.UserResponse](account, http.MethodGet, "/me", "get-current-user", "Get the signed-in user",
		http.StatusOK, authHandler.Me, http.StatusNotFound)

	registerEndpoint[dto.CreateProjectRequest, model.Project](projects, http.MethodPost, "", "create-project", "Create a project",
		http.StatusCreated, projectHandler.Create, http.StatusConflict)
	registerEndpoint[noBody, []model.Project](projects, http.MethodGet, "", "list-projects", "List up to 100 projects for the signed-in user",
		http.StatusOK, projectHandler.List)
	registerEndpoint[noBody, model.Project](projects, http.MethodGet, "/:id", "get-project", "Get a project and its members",
		http.StatusOK, projectHandler.Get, http.StatusForbidden, http.StatusNotFound)
	registerEndpoint[dto.UpdateProjectRequest, messageResponse](projects, http.MethodPatch, "/:id", "update-project", "Update a project as its owner",
		http.StatusOK, projectHandler.Update, http.StatusForbidden, http.StatusNotFound, http.StatusConflict)
	registerEndpoint[noBody, messageResponse](projects, http.MethodDelete, "/:id", "delete-project", "Delete a project as its owner",
		http.StatusOK, projectHandler.Delete, http.StatusForbidden, http.StatusNotFound)
	registerEndpoint[dto.AddMemberRequest, messageResponse](projects, http.MethodPost, "/:id/members", "add-project-member", "Add a user to a project as its owner",
		http.StatusOK, projectHandler.AddMember, http.StatusForbidden, http.StatusNotFound)

	registerEndpoint[dto.CreateTaskRequest, model.Task](projectTasks, http.MethodPost, "/:id/tasks", "create-task", "Create a task in a project",
		http.StatusCreated, taskHandler.Create, http.StatusForbidden, http.StatusConflict)
	registerEndpoint[noBody, []model.Task](projectTasks, http.MethodGet, "/:id/tasks", "list-tasks", "List up to 100 tasks in a project",
		http.StatusOK, taskHandler.List, http.StatusForbidden)
	registerEndpoint[noBody, model.Task](tasks, http.MethodGet, "/:id", "get-task", "Get a task with its assignees and comments",
		http.StatusOK, taskHandler.Get, http.StatusForbidden, http.StatusNotFound)
	registerEndpoint[dto.UpdateTaskRequest, messageResponse](tasks, http.MethodPatch, "/:id", "update-task", "Update a task",
		http.StatusOK, taskHandler.Update, http.StatusForbidden, http.StatusNotFound, http.StatusConflict)
	registerEndpoint[noBody, messageResponse](tasks, http.MethodDelete, "/:id", "delete-task", "Delete a task as the project owner",
		http.StatusOK, taskHandler.Delete, http.StatusForbidden, http.StatusNotFound)
	registerEndpoint[dto.AssignTaskRequest, messageResponse](tasks, http.MethodPost, "/:id/assignees", "assign-task", "Add project members to a task's assignees",
		http.StatusOK, taskHandler.Assign, http.StatusForbidden, http.StatusNotFound)
	registerEndpoint[dto.CreateCommentRequest, model.Comment](tasks, http.MethodPost, "/:id/comments", "add-task-comment", "Add a comment to a task",
		http.StatusCreated, taskHandler.AddComment, http.StatusForbidden, http.StatusNotFound, http.StatusConflict)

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
