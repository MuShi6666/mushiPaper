package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"mushiPaper/backend/internal/service"
)

const CurrentUserIDKey = "current_user_id"

type apiErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func AuthRequired(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		headerValue := c.GetHeader("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(headerValue, "Bearer"))
		if token == "" {
			c.JSON(http.StatusUnauthorized, apiErrorResponse{
				Code:    http.StatusUnauthorized,
				Message: "authorization token is required",
			})
			c.Abort()
			return
		}

		claims, err := authService.ParseToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, apiErrorResponse{
				Code:    http.StatusUnauthorized,
				Message: "invalid authorization token",
			})
			c.Abort()
			return
		}

		c.Set(CurrentUserIDKey, claims.UserID)
		c.Next()
	}
}
