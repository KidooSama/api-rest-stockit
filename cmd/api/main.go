package main

import (
	"github.com/KidooSama/api-rest-stockit/internal/handlers"
	"github.com/KidooSama/api-rest-stockit/internal/repositories"
	"github.com/KidooSama/api-rest-stockit/internal/usecases"
)

// cadastrar listar users
// handler <- usecases/services <- repositories

func main() {
	repos := repositories.New()
	usecases := usecases.New(repos)
	handler := handlers.New(usecases)

	handler.Listen(8080)

}
