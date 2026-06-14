package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// 1. Создаем логгер, который пишет в стандартный вывод (консоль)
	logger := log.New(os.Stdout, "SERVER: ", log.LstdFlags|log.Lshortfile)

	// 2. Создаем сервер с помощью нашей функции из пакета server
	srv := server.NewServer(logger)

	logger.Println("Сервер успешно запущен на порту :8080...")

	// 3. Запускаем сервер. Если при запуске возникнет ошибка, выводим её через Fatal.
	// Ошибка http.ErrServerClosed возникает при нормальном закрытии, её не считаем критической.
	if err := srv.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("Критическая ошибка при работе сервера: %v", err)
	}
}
