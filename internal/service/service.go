package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Переменная для ошибки на случай, если нам передали пустую строку
var ErrEmptyString = errors.New("строка для конвертации не может быть пустой")

// ConvertAutomatically определяет тип данных и конвертирует строку
func ConvertAutomatically(input string) (string, error) {
	// Убираем лишние пробелы по краям строки
	cleaned := strings.TrimSpace(input)
	if cleaned == "" {
		return "", ErrEmptyString
	}

	// Набор русских букв для проверки.
	// Если в строке есть хотя бы одна русская буква, значит это обычный текст.
	russianAlphabet := "абвгдеёжзийклмнопрстуфхцчшщъыьэюяАБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ"

	if strings.ContainsAny(cleaned, russianAlphabet) {
		// Это текст -> конвертируем в Морзе
		// Функция ToMorse взята из пакета morse, предоставленного Практикумом
		result := morse.ToMorse(cleaned)
		return result, nil
	}

	// Если русских букв нет, считаем, что это код Морзе -> конвертируем в текст
	result := morse.ToText(cleaned)
	return result, nil
}
