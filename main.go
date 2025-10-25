package main

import "fmt"

func main() {
	fmt.Println("Text Analyzer")
	fmt.Println("=============")

	text := "Hello, World!"
	fmt.Printf("Analyzing text: %s\n", text)

	charCount := len(text)
	fmt.Printf("Character count: %d\n", charCount)
}
