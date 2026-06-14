package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server задает структуру сервера с полями для логгера и http-сервера согласно ТЗ
type Server struct {
	Logger *log.Logger
	Server *http.Server
}

// NewServer принимает логгер, создает http-роутер, регистрирует хендлеры и настраивает http.Server
func NewServer(logger *log.Logger) *Server {
	// Создаем http-роутер
	mux := http.NewServeMux()

	// Регистрируем хендлеры в http-роутере
	mux.HandleFunc("/", handlers.IndexHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	// Создаем экземпляр структуры http.Server с настройками из ТЗ
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// Возвращаем ссылку (указатель) на структуру вашего сервера
	return &Server{
		Logger: logger,
		Server: httpServer,
	}
}
