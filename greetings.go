package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

// Hello devuelve saludo para una persona específica

func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("name is required")
	}
	message := fmt.Sprintf(randomFormat(), name)
	return message, nil
}

func Hellos(names []string) (map[string]string, error) {
	messages := make(map[string]string)

	for _, name := range names {
		message, err := Hello(name)
		if err != nil {
			return nil, err
		}
		messages[name] = message
	}
	return messages, nil
}

func randomFormat() string {

	formats := []string{
		"Hola, %v! ¿Como estas?",
		"Hola, %v! ¿Que tal?",
		"Hola, %v! ¿Como estas?",
		"Hola, %v! ¿Que tal?",
	}

	return formats[rand.Intn(len(formats))]

}
