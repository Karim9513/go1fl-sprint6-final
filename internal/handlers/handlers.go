package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// IndexHandler возвращает HTML из файла index.html для корневого эндпоинта /
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "index.html")
}

// UploadHandler обрабатывает загрузку файла, конвертирует данные и сохраняет результат
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// 1. Парсим html-форму (задаем лимит памяти, например, 10 МБ)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 2. Получаем файл из формы (используем имя поля из index.html — "myFile")
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Не удалось получить файл из формы", http.StatusInternalServerError)
		return
	}
	defer file.Close() // Обязательно закрываем файл

	// 3. Прочитываем данные из файла
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Не удалось прочитать файл", http.StatusInternalServerError)
		return
	}

	// 4. Передаем эти данные в функцию автоопределения из пакета service
	inputStr := string(fileBytes)
	convertedStr, err := service.ConvertAutomatically(inputStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 5. Генерируем имя файла строго с помощью time.Now().UTC().String()
	timeStr := time.Now().UTC().String()

	// Заменяем пробелы и двоеточия, чтобы имя файла было валидным в операционной системе
	timeStr = strings.ReplaceAll(timeStr, " ", "_")
	timeStr = strings.ReplaceAll(timeStr, ":", "-")

	// 6. Получаем расширение файла с помощью filepath.Ext()
	ext := filepath.Ext(header.Filename)
	outFileName := timeStr + ext

	// 7. Создаем локальный файл
	outFileWriter, err := os.Create(outFileName)
	if err != nil {
		http.Error(w, "Не удалось создать локальный файл", http.StatusInternalServerError)
		return
	}
	defer outFileWriter.Close()

	// 8. Записываем в локальный файл результат конвертации строки
	_, err = outFileWriter.WriteString(convertedStr)
	if err != nil {
		http.Error(w, "Не удалось записать данные в файл", http.StatusInternalServerError)
		return
	}

	// 9. Возвращаем результат конвертации строки
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(convertedStr))
}
