package main

import (
    "fmt"

    "github.com/sahu-ayush/go-private-library-poc/greetings"
)

func main() {
    message := greetings.Hello("Ayush")
    fmt.Println(message)
}