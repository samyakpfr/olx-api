package config

import ("github.com/joho/godotenv"
		"os"
)

type Config struct{
	Port string
	Env string
}

func MustLoad() Config{
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == ""{
		panic("PORT is empty")
	}

	env := os.Getenv("ENV")
	if env == ""{
		panic("ENV is empty")
	}

	return Config{
		Port: port,
		Env: env,
}}