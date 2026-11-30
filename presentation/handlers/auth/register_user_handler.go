package auth

import (
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	schema "giandev/ms/presentation/schema/auth"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewRegisterUserHandler(service service_application.RegisterUserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := c.MustGet("body").(*schema.RegisterUserBody)
		if !ok {
			c.JSON(http.StatusBadRequest, dtos.APIResponse{Status: http.StatusBadRequest, Success: false, Message: "invalid body", ServerTime: time.Now().UTC()})
			return
		}

		user, err := service.ExecuteService(c.Request.Context(), body.Email, body.FullName, body.Password, value_object.Role(body.Role))
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		c.JSON(http.StatusCreated, dtos.APIResponse{
			Status:     http.StatusCreated,
			Success:    true,
			Message:    "user registered",
			ServerTime: time.Now().UTC(),
			Data:       mappers.MapUserToDto(user),
		})
	}
}
