package auth

import (
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	schema "giandev/ms/presentation/schema/auth"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewLoginHandler(service service_application.LoginService) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := c.MustGet("body").(*schema.LoginBody)
		if !ok {
			c.JSON(http.StatusBadRequest, dtos.APIResponse{Status: http.StatusBadRequest, Success: false, Message: "invalid body", ServerTime: time.Now().UTC()})
			return
		}

		res, err := service.ExecuteService(c.Request.Context(), body.Email, body.Password)
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "authenticated",
			ServerTime: time.Now().UTC(),
			Data: dtos.AuthResponseDto{
				Token:     res.Token,
				ExpiresAt: res.ExpiresAt,
				User:      mappers.MapUserToDto(res.User),
			},
		})
	}
}
