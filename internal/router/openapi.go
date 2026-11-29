package router

import (
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"taskflow/internal/response"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
)

const bearerAuthScheme = "bearerAuth"

type documentedRoutes struct {
	group  *gin.RouterGroup
	spec   *huma.OpenAPI
	tag    string
	bearer bool
}

type noBody struct{}

type healthResponse struct {
	Status string `json:"status" enum:"ok"`
}

type messageResponse struct {
	Message string `json:"message"`
}

type successResponse[T any] struct {
	Success bool `json:"success" enum:"true"`
	Data    T    `json:"data" nullable:"false"`
}

type errorResponse struct {
	Success bool               `json:"success" enum:"false"`
	Error   response.ErrorBody `json:"error"`
}

func newOpenAPI(r *gin.Engine) *huma.OpenAPI {
	config := huma.DefaultConfig("Taskflow API", "1.0.0")
	config.Info.Description = "Manage projects, members, tasks, assignees, and comments. Sign in to obtain a JWT for protected operations."
	config.Tags = []*huma.Tag{
		{Name: "Health"},
		{Name: "Authentication"},
		{Name: "Projects"},
		{Name: "Tasks"},
	}
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		bearerAuthScheme: {Type: "http", Scheme: "bearer", BearerFormat: "JWT"},
	}
	// Gin writes the responses, so Huma's schema link transformer is unused.
	config.CreateHooks = nil
	// Huma caches each spec on its first request. Let that request finish
	// populating the cache before serving concurrent requests for the same format.
	exports := map[string]*sync.Once{}
	for _, suffix := range []string{".json", ".yaml", "-3.0.json", "-3.0.yaml"} {
		exports[config.OpenAPIPath+suffix] = new(sync.Once)
	}
	docs := r.Group("", func(c *gin.Context) {
		if export := exports[c.FullPath()]; export != nil {
			first := false
			export.Do(func() {
				first = true
				c.Next()
			})
			if first {
				return
			}
		}
		c.Next()
	})
	return humagin.NewWithGroup(r, docs, config).OpenAPI()
}

// registerEndpoint adds the Gin handler and its OpenAPI operation together.
func registerEndpoint[Input, Output any](routes documentedRoutes, method, path, id, summary string, status int, handler gin.HandlerFunc, errors ...int) {
	// Handle takes a path relative to the group. Gin uses the same join for FullPath.
	routes.group.Handle(method, path, handler)
	fullPath := strings.TrimSuffix(routes.group.BasePath(), "/") + path
	registry := routes.spec.Components.Schemas
	operation := &huma.Operation{
		Method:      method,
		OperationID: id,
		Summary:     summary,
		Tags:        []string{routes.tag},
		Responses: map[string]*huma.Response{
			strconv.Itoa(status): {
				Description: http.StatusText(status),
				Content:     jsonContent(registry.Schema(reflect.TypeFor[successResponse[Output]](), true, "")),
			},
		},
	}

	segments := strings.Split(fullPath, "/")
	for i, segment := range segments {
		name, parameter := strings.CutPrefix(segment, ":")
		if parameter {
			operation.Parameters = append(operation.Parameters, &huma.Param{
				Name: name, In: "path", Required: true, Description: "Positive resource ID",
				Schema: &huma.Schema{Type: huma.TypeInteger, Minimum: new(1.0)},
			})
			segments[i] = "{" + name + "}"
		}
	}
	operation.Path = strings.Join(segments, "/")

	if input := reflect.TypeFor[Input](); input != reflect.TypeFor[noBody]() {
		schema := registry.Schema(input, true, "")
		// Gin accepts extra JSON keys when binding request DTOs.
		if component := registry.SchemaFromRef(schema.Ref); component != nil {
			component.AdditionalProperties = true
		}
		operation.RequestBody = &huma.RequestBody{Required: true, Content: jsonContent(schema)}
	}
	if operation.RequestBody != nil || len(operation.Parameters) > 0 {
		errors = append(errors, http.StatusBadRequest)
	}
	if routes.bearer {
		operation.Security = []map[string][]string{{bearerAuthScheme: {}}}
		errors = append(errors, http.StatusUnauthorized)
	}
	if routes.tag != "Health" {
		errors = append(errors, http.StatusInternalServerError, http.StatusGatewayTimeout)
	}
	for _, code := range errors {
		operation.Responses[strconv.Itoa(code)] = &huma.Response{
			Description: http.StatusText(code),
			Content:     jsonContent(registry.Schema(reflect.TypeFor[errorResponse](), true, "")),
		}
	}
	routes.spec.AddOperation(operation)
}

func jsonContent(schema *huma.Schema) map[string]*huma.MediaType {
	return map[string]*huma.MediaType{"application/json": {Schema: schema}}
}
