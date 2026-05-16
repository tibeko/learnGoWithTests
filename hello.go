package main

import "fmt"

// Constants
const englishHelloPrefix = "Hello, "

// First fucntion
func Hello(name string) string {
	if name == "" {
		name = "World"
	}
	return englishHelloPrefix + name
}

func main() {
	fmt.Println(Hello("Chris"))
}
