package main

import (
	"fmt"

	"github.com/pedroportow/concurrent-web-crawler/internal/crawler"
)

const URL = "https://books.toscrape.com/"

func main() {
	fmt.Println("eaea")

	c := crawler.New(&crawler.Config{
		InitialURL:  URL,
		MaxDepth:    3,
		WorkerCount: 10,
	})

	c.Run()
}
