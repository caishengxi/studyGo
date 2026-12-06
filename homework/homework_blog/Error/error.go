package errinfo

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func ResponseErrorInfo(c *gin.Context, code int, message string) {
	c.JSON(code, ErrorResponse{
		Code:    code,
		Message: message,
	})
}

func CommonError(message string, err interface{}) {
	fmt.Println(message)
	panic(err)
}
