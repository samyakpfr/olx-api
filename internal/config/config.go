package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	Port        string
	Env         string
	DatabaseUrl string
}

func MustLoad() Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found...")
	}

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT is empty")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV is empty")
	}

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		panic("DATABASE_URL is empty")
	}

	return Config{
		Port:        port,
		Env:         env,
		DatabaseUrl: dbUrl,
	}
}
