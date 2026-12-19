package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/KidooSama/api-rest-stockit/internal/models"
)

func main() {

	request := models.CreateUserRequest{
		Name:  "Kido",
		Email: "kido@email.com",
	}
	req, err := json.Marshal(request)
	if err != nil {
		panic(err)
	}

	resp, err := http.Post("http://localhost:8080/users", "aplication/json", bytes.NewReader(req))
	if err != nil {
		panic(err)
	}
	if resp.StatusCode != http.StatusCreated {
		var responseAPI models.ErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&responseAPI); err != nil {
			panic(err)
		}
		panic(responseAPI.Reason)
	}

	var responseAPI models.CreateUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&responseAPI); err != nil {
		panic(err)
	}

	fmt.Println("New user created", responseAPI)
}
