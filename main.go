package main

import (
	"fmt"
	"time"
)

func main() {
	colors := []string{
		"\033[31m", //Red
		"\033[33m", //Yellow
		"\033[32m", //Green
		"\033[36m", //Cyan
		"\033[34m", //Blue
		"\033[35m", //Magenta
	}
	reset := "\033[0m"

	text := "🌈 GO makes me happy"

	for {
		for _, c := range colors {
			fmt.Printf("\033[H\033[2J")
			fmt.Println(c, text, reset)
			time.Sleep(150 * time.Millisecond)
		}
	}
}
