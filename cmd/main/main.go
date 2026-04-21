package main

import (
	"context"
	"time"

	"github.com/pedroportow/concurrent-web-crawler/internal/crawler"
)

const URL = "https://books.toscrape.com/"

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	c := crawler.New(&crawler.Config{
		InitialURL:  URL,
		MaxDepth:    10,
		WorkerCount: 10,
	})

	c.Run(ctx)
}
