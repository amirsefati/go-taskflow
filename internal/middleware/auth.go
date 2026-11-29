package middleware

import (
	"net/http"
	"strings"

	"taskflow/internal/response"
	"taskflow/internal/security"

	"github.com/gin-gonic/gin"
)

const UserIDKey = "authenticated_user_id"

func Auth(manager *security.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")

		parts := strings.Fields(header)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

			response.Fail(
				c,
				http.StatusUnauthorized,
				"UNAUTHORIZED",
				"Missing or invalid authorization header",
			)

			return
		}

		userID, err := manager.Verify(parts[1])

		if err != nil {
			response.HandleError(c, err)
			return
		}

		c.Set(UserIDKey, userID)

		c.Next()
	}
}

func GetUserID(c *gin.Context) uint {
	value, exists := c.Get(UserIDKey)

	if !exists {
		return 0
	}

	id, ok := value.(uint)

	if !ok {
		return 0
	}

	return id
}
