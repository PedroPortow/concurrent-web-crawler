package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/pedroportow/concurrent-web-crawler/internal/crawler"
)

const URL = "https://books.toscrape.com/"
const outputFile = "products.json"

func main() {
	start := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	config := &crawler.Config{
		InitialURL:  URL,
		MaxDepth:    999,
		WorkerCount: 32,
	}

	c := crawler.New(config)

	products := c.Run(ctx)

	data, err := json.MarshalIndent(products, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(outputFile, data, 0o644); err != nil {
		log.Fatal(err)
	}

	fmt.Printf(
		"WORKERS -> %d PRODUCTES -> %d TEMPO=%s\n",
		config.WorkerCount,
		len(products),
		time.Since(start),
	)
}
