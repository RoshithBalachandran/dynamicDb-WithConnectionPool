package config

import (
	"log"
	"os"
	"strconv"

	// "time"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	AppPort       string
	Secret        string
	MaxConn       int
	IdlConn       int
	TimeLimit     int
	FailedAttempt int
}

func LoadAppConfig() *AppConfig {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("failed to load .env")
	}

	max, _ := strconv.Atoi(os.Getenv("MAX_CONN"))
	idl, _ := strconv.Atoi(os.Getenv("IDLE_CONN"))
	timelimit, _ := strconv.Atoi(os.Getenv("TIME_LIMIT"))
	failed, _ := strconv.Atoi(os.Getenv("FAILED_ATTEMPT"))
	return &AppConfig{
		AppPort:       os.Getenv("APP_PORT"),
		Secret:        os.Getenv("SECRET_KEY"),
		MaxConn:       max,
		IdlConn:       idl,
		TimeLimit:     timelimit,
		FailedAttempt: failed,
	}
}
