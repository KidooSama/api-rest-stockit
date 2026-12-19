package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost, DBPort, DBUser, DBPassword, DBName, DBSSLMode, APIPort string
}

// carregar todas as variaveis de ambiente e checar cada uma
// obs: fica aberto a deixar mais clean essa parte depois
func Load() (*Config, error) {
	_ = godotenv.Load()

	host, ok := os.LookupEnv("DB_HOST")
	if !ok || host == "" {
		return nil, errors.New("variável DB_HOST não definida")
	}
	port, ok := os.LookupEnv("DB_PORT")
	if !ok || port == "" {
		return nil, errors.New("variável DB_PORT não definida")
	}
	user, ok := os.LookupEnv("DB_USER")
	if !ok || user == "" {
		return nil, errors.New("variável DB_USER não definida")
	}
	pass, ok := os.LookupEnv("DB_PASSWORD")
	if !ok || pass == "" {
		return nil, errors.New("variável DB_PASSWORD não definida")
	}
	name, ok := os.LookupEnv("DB_NAME")
	if !ok || name == "" {
		return nil, errors.New("variável DB_NAME não definida")
	}
	ssl, ok := os.LookupEnv("DB_SSLMODE")
	if !ok || ssl == "" {
		return nil, errors.New("variável DB_SSLMODE não definida")
	}
	api, ok := os.LookupEnv("API_PORT")
	if !ok || api == "" {
		return nil, errors.New("variável API_PORT não definida")
	}
	return &Config{
		DBHost:     host,
		DBPort:     port,
		DBUser:     user,
		DBPassword: pass,
		DBName:     name,
		DBSSLMode:  ssl,
		APIPort:    api,
	}, nil

}

//Aí dentro do Load() você só chama ela para cada chave
//(host, err := getRequiredEnv("DB_HOST"),
//checa if err != nil { return nil, err },
//e no fim monta o return &Config{...}, nil).

// func getRequiredEnv(key string) (string, error) {
// 	val, ok := os.LookupEnv(key)
// 	if !ok || val == "" {
// 		return "", fmt.Errorf("variável %s não definida", key)
// 	}
// 	return val, nil
// }
