package middlewares

import (
	"errors"
	"gerenciamento/internal/httpx"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc{
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0{
			return
		}

		err := c.Errors.Last().Err

		var appErr *httpx.AppError
		if errors.As(err, &appErr){
			c.JSON(appErr.Status, gin.H{
				"error": appErr.Message,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "teste no middleware",
		})
	}
}