package handlers

import (
	"fmt"
	"log/slog"

	"github.com/KidooSama/api-rest-stockit/internal/usecases"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	useCases *usecases.UseCases
	router   *gin.Engine
}

func New(useCases *usecases.UseCases) *Handlers {
	h := &Handlers{useCases: useCases, router: gin.Default()}
	h.RegisterUserEndpoints()
	return h

}
func (h *Handlers) Listen(port int) error {
	slog.Info("listening on", "port", port)
	return h.router.Run(
		fmt.Sprintf(":%d", port),
	)
}
