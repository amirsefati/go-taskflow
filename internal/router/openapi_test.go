package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"taskflow/internal/handler"

	"github.com/danielgtaylor/huma/v2"
)

func TestOpenAPI(t *testing.T) {
	r := New(handler.NewAuthHandler(nil), handler.NewProjectHandler(nil), handler.NewTaskHandler(nil), nil)

	// Exercise concurrent first requests for each of Huma's cached exports.
	exports := []struct{ path, version string }{
		{"/openapi.json", "3.1.0"}, {"/openapi.yaml", "3.1.0"},
		{"/openapi-3.0.json", "3.0.3"}, {"/openapi-3.0.yaml", "3.0.3"},
	}
	t.Run("exports", func(t *testing.T) {
		for _, export := range exports {
			for range 2 {
				t.Run(export.path, func(t *testing.T) {
					t.Parallel()
					rec := httptest.NewRecorder()
					r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, export.path, nil))
					if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), export.version) {
						t.Fatalf("%s returned HTTP %d, want OpenAPI %s", export.path, rec.Code, export.version)
					}
				})
			}
		}
	})

	docs := httptest.NewRecorder()
	r.ServeHTTP(docs, httptest.NewRequest(http.MethodGet, "/docs", nil))
	if docs.Code != http.StatusOK || !strings.Contains(docs.Body.String(), "/openapi.yaml") {
		t.Fatalf("/docs returned HTTP %d without a link to the OpenAPI YAML", docs.Code)
	}

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	var spec struct {
		Paths      map[string]map[string]huma.Operation `json:"paths"`
		Components struct {
			SecuritySchemes map[string]huma.SecurityScheme `json:"securitySchemes"`
			Schemas         map[string]huma.Schema         `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	scheme := spec.Components.SecuritySchemes[bearerAuthScheme]
	if scheme.Type != "http" || scheme.Scheme != "bearer" || scheme.BearerFormat != "JWT" {
		t.Fatalf("unexpected bearer scheme: %+v", scheme)
	}

	for _, route := range r.Routes() {
		if route.Path != "/health" && !strings.HasPrefix(route.Path, "/api/v1/") {
			continue
		}
		path := strings.ReplaceAll(route.Path, "/:id", "/{id}")
		op, found := spec.Paths[path][strings.ToLower(route.Method)]
		if !found || op.OperationID == "" || len(op.Responses) == 0 {
			t.Errorf("missing OpenAPI operation for %s %s", route.Method, route.Path)
			continue
		}
		public := path == "/health" || path == "/api/v1/auth/register" || path == "/api/v1/auth/login"
		protected := false
		for _, requirement := range op.Security {
			_, protected = requirement[bearerAuthScheme]
			if protected {
				break
			}
		}
		if protected == public {
			t.Errorf("%s %s documents bearer auth = %t, want %t", route.Method, path, protected, !public)
		}
	}

	assign := spec.Paths["/api/v1/tasks/{id}/assignees"]["post"]
	if len(assign.Parameters) != 1 || assign.Parameters[0].Name != "id" || !assign.Parameters[0].Required {
		t.Fatal("task assignee operation is missing its required ID parameter")
	}
	if assign.RequestBody == nil || !assign.RequestBody.Required || assign.Responses["400"] == nil || assign.Responses["401"] == nil {
		t.Fatal("task assignee operation is missing its JSON request body or error responses")
	}
	schemaRef := assign.RequestBody.Content["application/json"].Schema.Ref
	schema := spec.Components.Schemas[strings.TrimPrefix(schemaRef, "#/components/schemas/")]
	ids := schema.Properties["user_ids"]
	if ids == nil || ids.MaxItems == nil || *ids.MaxItems != 50 || ids.Items == nil || ids.Items.Minimum == nil || *ids.Items.Minimum != 1 {
		t.Fatal("assignee schema must describe an array of up to 50 positive IDs")
	}
}
