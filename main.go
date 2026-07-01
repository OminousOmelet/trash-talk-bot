package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	user_input := os.Args[1]
	app_out, err := bot_output(user_input)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Bot1 says '%s'\n", app_out)
}
