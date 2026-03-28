package main

import (
	"fmt"
	"time"
)

func main() {
	canal := make(chan string)
	go pong(canal)
	canal <- "ping"
	go ping(canal)
	fmt.Scanln()
}

func ping(canal chan string) {
	for {
		fmt.Println(<-canal)
		time.Sleep(1 * time.Second)
		canal <- "ping"
	}
}

func pong(canal chan string) {
	for {
		fmt.Println(<-canal)
		time.Sleep(1 * time.Second)
		canal <- "pong"
	}
}
