package main

import (
	"fmt"
)

const (
	spanish              = "Spanish"
	french               = "French"
	portugese            = "Portugese"
	englishHelloPrefix   = "Hello, "
	spanishHelloPrefix   = "Hola, "
	frenchHelloPrefix    = "Bonjour, "
	portugeseHelloPrefix = "Olá, "
)

// Hello returns a greeting message for the given name.
func Hello(name string, language string) string {
	if name == "" {
		name = "World"
	}

	return greetingPrefix(language) + name
}

func greetingPrefix(language string) (prefix string) {
	switch language {
	case spanish:
		prefix = spanishHelloPrefix
	case french:
		prefix = frenchHelloPrefix
	case portugese:
		prefix = portugeseHelloPrefix
	default:
		prefix = englishHelloPrefix
	}
	return
}

func main() {
	fmt.Println(Hello("Jean", "French"))
}
