package main

import (
	"fmt"
)

const (
	spanish  = "Spanish"
	french   = "French"
	georgian = "Georgian"

	englishHelloPrefix = "Hello, "
	spanishHelloPrefix = "Hola, "
	frenchHelloPrefix  = "Bonjour, "
	georgiaHelloPrefix = "Gamarjoba, "
)

func Hello(name, language string) string {
	if name == "" {
		name = "World"
	}

	return greetingPrefix(language) + name
}

func greetingPrefix(language string) (prefix string) {
	switch language {
	case french:
		prefix = frenchHelloPrefix
	case spanish:
		prefix = spanishHelloPrefix
	case georgian:
		prefix = georgiaHelloPrefix

	default:
		prefix = englishHelloPrefix
	}

	return

}

func main() {
	fmt.Println("World")
}
