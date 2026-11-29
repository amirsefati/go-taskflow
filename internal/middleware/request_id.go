package middleware

import (
    "context"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type requestIDKey struct{}

func RequestID() gin.HandlerFunc {
    return func(c *gin.Context) {
        id := uuid.NewString()

        c.Set("request_id", id)
        c.Header("X-Request-ID", id)

        ctx := context.WithValue(
            c.Request.Context(),
            requestIDKey{},
            id,
        )

        c.Request = c.Request.WithContext(ctx)

        c.Next()
    }
}

func RequestIDFromContext(ctx context.Context) string {
    id, _ := ctx.Value(requestIDKey{}).(string)

    return id
}