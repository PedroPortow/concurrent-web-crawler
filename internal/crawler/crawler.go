package crawler

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"golang.org/x/net/html"
)

type Config struct {
	InitialURL  string
	MaxDepth    int
	WorkerCount int
}

type Crawler struct {
	config *Config
}

func New(config *Config) *Crawler {
	return &Crawler{config}
}

func (c *Crawler) Run() {
	results := make(chan string)

	c.fetch(c.config.InitialURL)

	// for i := 0; i < c.config.WorkerCount; i++ {
	// 	c.worker(results)
	// }

	for r := range results {
		fmt.Println(r)
	}
}

// func (c *Crawler) worker(results chan<- string) {
// 	for url := range results {
// 		c.fetch(url)
// 	}
// }

func (c *Crawler) fetch(url string) {
	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		fmt.Println(err)
		return
	}

	req.Header.Set("User-agent", "crawling go")

	resp, err := http.DefaultClient.Do(req)

	body, err := io.ReadAll(resp.Body)
	html := string(body)

	node, err := c.parse(html)
	if err != nil {
		fmt.Println(err)
		return
	}

	print(node)
	if err != nil {
		fmt.Println(err)
		return
	}
}

func (c *Crawler) parse(body string) (*html.Node, error) {
	node, err := html.Parse(strings.NewReader(body))

	if err != nil {
		return nil, err
	}

	return node, nil
}
