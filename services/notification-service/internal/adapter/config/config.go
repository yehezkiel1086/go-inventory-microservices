package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type (
	Container struct {
		App      *App
		GRPC     *GRPC
		Rabbitmq *Rabbitmq
		DB       *DB
		SMTP     *SMTP
	}

	App struct {
		Name string
		Env  string
	}

	GRPC struct {
		Host           string
		Port           string
		AllowedOrigins string
	}

	Rabbitmq struct {
		Host     string
		Port     string
		User     string
		Password string
	}

	SMTP struct {
		Host     string
		Port     string
		User     string
		Password string
	}

	DB struct {
		Host     string
		Port     string
		User     string
		Password string
		Name     string
	}
)

func New() (*Container, error) {
	if os.Getenv("APP_ENV") != "production" {
		err := godotenv.Load()
		if err != nil {
			errMsg := fmt.Errorf("unable to load .env: %v", err.Error())
			return nil, errMsg
		}
	}

	App := &App{
		Name: os.Getenv("APP_NAME"),
		Env:  os.Getenv("APP_ENV"),
	}

	GRPC := &GRPC{
		Host:           os.Getenv("GRPC_HOST"),
		Port:           os.Getenv("GRPC_PORT"),
		AllowedOrigins: os.Getenv("GRPC_ALLOWED_ORIGINS"),
	}

	Rabbitmq := &Rabbitmq{
		Host:     os.Getenv("RABBITMQ_HOST"),
		Port:     os.Getenv("RABBITMQ_PORT"),
		User:     os.Getenv("RABBITMQ_USER"),
		Password: os.Getenv("RABBITMQ_PASSWORD"),
	}

	DB := &DB{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
	}

	SMTP := &SMTP{
		Host:     os.Getenv("SMTP_HOST"),
		Port:     os.Getenv("SMTP_PORT"),
		User:     os.Getenv("SMTP_USER"),
		Password: os.Getenv("SMTP_PASSWORD"),
	}

	return &Container{
		App:      App,
		GRPC:     GRPC,
		Rabbitmq: Rabbitmq,
		DB:       DB,
		SMTP:     SMTP,
	}, nil
}
