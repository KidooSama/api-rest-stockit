package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/KidooSama/api-rest-stockit/internal/models"
	"github.com/KidooSama/api-rest-stockit/internal/usecases"
	"github.com/gin-gonic/gin"
)

var ErrInternalServer = "internal server error"

func (h *Handlers) RegisterUserEndpoints() {
	h.router.GET("/users", h.GetAllUsers)
	h.router.POST("/users", h.addUser)
}

func (h *Handlers) GetAllUsers(c *gin.Context) {
	users, err := h.useCases.GetAll(c.Request.Context())
	if err != nil {
		slog.Error("failed to get users", "error ", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Reason: ErrInternalServer})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *Handlers) addUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Reason: err.Error()})
		return
	}
	//verificar tipo do erro e dar status code apracada um
	id, err := h.useCases.Add(c.Request.Context(), req)
	if err != nil {
		if errors.Is(usecases.ErrUserAlreadyExist, err) {
			c.JSON(http.StatusConflict, models.ErrorResponse{Reason: err.Error()})
			return
		}
		slog.Error("failed to create user", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Reason: ErrInternalServer})
		return
	}

	c.JSON(http.StatusCreated, models.CreateUserResponse{NewUserID: id})
}
