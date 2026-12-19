package handlers

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/KidooSama/api-rest-stockit/internal/usecases"
)

type Handlers struct {
	useCases *usecases.UseCases
}

func New(useCases *usecases.UseCases) *Handlers {
	return &Handlers{useCases: useCases}
}
func (h Handlers) Listen(port int) error {
	h.RegisterUserEndpoints()
	slog.Info("listening on", "port", port)
	return http.ListenAndServe(
		fmt.Sprintf(":%v", port),
		nil,
	)
}
