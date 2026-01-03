package config

import (
	"fmt"

	"github.com/joho/godotenv"
)

type Config struct {
	Api ApiConfig
}

type ApiConfig struct {
	Url string
}

type Env struct {
	ApiUrl string
}

func Load() (Config, error) {
	env, err := LoadEnv()
	if err != nil {
		return Config{}, err
	}

	apiConfig := LoadApiConfig(env)

	return Config{
		Api: apiConfig,
	}, nil
}

func LoadApiConfig(env Env) ApiConfig {
	return ApiConfig{
		Url: env.ApiUrl,
	}
}

func LoadEnv(filenames ...string) (Env, error) {
	envMap, err := godotenv.Read(filenames...)
	if err != nil {
		return Env{}, err
	}

	env := Env{}
	errFmt := "Environment variable %s must be set and must not be empty."

	apiUrl, ok := envMap["API_URL"]
	if !ok || len(apiUrl) == 0 {
		return Env{}, fmt.Errorf(errFmt, "API_URL")
	}

	env.ApiUrl = apiUrl

	return env, nil
}
