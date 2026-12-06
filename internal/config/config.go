package config

import ("github.com/joho/godotenv"
		"os"
		"log"
)

type Config struct{
	Port string
	Env string
}

func MustLoad() Config{
	if err := godotenv.Load(); err != nil{
		log.Println("No .env file found...")
	}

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