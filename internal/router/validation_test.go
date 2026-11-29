package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"taskflow/internal/handler"
	"taskflow/internal/response"
	"taskflow/internal/security"
)

func TestRequestValidationResponse(t *testing.T) {
	jwtManager := security.NewJWTManager("validation-test-secret", time.Hour)
	token, err := jwtManager.Generate(1)
	if err != nil {
		t.Fatal(err)
	}
	// Invalid requests should return before reaching the services.
	router := New(handler.NewAuthHandler(nil), handler.NewProjectHandler(nil), handler.NewTaskHandler(nil), jwtManager)

	tests := []struct {
		name    string
		path    string
		body    string
		message string
		details []response.FieldError
	}{
		{
			name:    "invalid registration fields",
			path:    "/api/v1/auth/register",
			body:    `{"name":"Ada","email":"invalid"}`,
			message: "Request validation failed",
			details: []response.FieldError{
				{Field: "email", Message: "Invalid email address"},
				{Field: "password", Message: "This field is required"},
			},
		},
		{
			name:    "malformed login body",
			path:    "/api/v1/auth/login",
			body:    `{"email":}`,
			message: "Invalid JSON or field type",
		},
		{
			name:    "wrong project field type",
			path:    "/api/v1/projects",
			body:    `{"name":123}`,
			message: "Invalid JSON or field type",
		},
		{
			name:    "invalid assignee at an array index",
			path:    "/api/v1/tasks/1/assignees",
			body:    `{"user_ids":[1,0]}`,
			message: "Request validation failed",
			details: []response.FieldError{{Field: "user_ids[1]", Message: "Must be greater than 0"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400. Body: %s", rec.Code, rec.Body)
			}
			var got response.APIResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			want := response.ErrorBody{Code: "VALIDATION_ERROR", Message: tt.message, Details: tt.details}
			if got.Success || !reflect.DeepEqual(got.Error, &want) {
				t.Fatalf("body = %s, want success false and error %+v", rec.Body, want)
			}
			if tt.details == nil && strings.Contains(rec.Body.String(), `"details"`) {
				t.Fatalf("body-level errors should omit details: %s", rec.Body)
			}
		})
	}
}
