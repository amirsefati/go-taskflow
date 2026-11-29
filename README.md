# Taskflow API

Start the API with `go run ./cmd/api` after configuring PostgreSQL and `JWT_SECRET`. The URLs below use port `8080`, as in `mock.http`. Use your configured `APP_PORT` if it differs.

| URL | Purpose |
| --- | --- |
| [localhost:8080/docs](http://localhost:8080/docs) | Interactive API reference |
| [localhost:8080/openapi.json](http://localhost:8080/openapi.json) | OpenAPI 3.1 JSON |
| [localhost:8080/openapi.yaml](http://localhost:8080/openapi.yaml) | OpenAPI 3.1 YAML |
| [localhost:8080/openapi-3.0.json](http://localhost:8080/openapi-3.0.json) | OpenAPI 3.0 JSON for compatible tooling |
| [localhost:8080/openapi-3.0.yaml](http://localhost:8080/openapi-3.0.yaml) | OpenAPI 3.0 YAML for compatible tooling |

To try a protected operation, register an account and sign in under **Authentication**. Copy `data.access_token` from the sign-in response and paste it into the operation's bearer authentication field.

When adding an endpoint, use `registerEndpoint` in `internal/router/router.go` to register the Gin handler and its OpenAPI operation together. Keep schema tags on the request DTO in sync with its Gin `binding` tags.
