package crawler

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"

	"github.com/PuerkitoBio/goquery"
)

type Config struct {
	InitialURL  string
	MaxDepth    int
	WorkerCount int
}

type Job struct {
	URL   string
	Depth int
}

type Product struct {
	Title        string `json:"title"`
	ProductURL   string `json:"product_url"`
	ImageURL     string `json:"image_url"`
	Price        string `json:"price"`
	Availability string `json:"availability"`
	Rating       string `json:"rating"`
}

type Page struct {
	URL      string
	Links    []string
	Products []Product
}

type Result struct {
	Job  Job
	Page Page
}

type Crawler struct {
	config *Config
	client *http.Client

	jobs    chan Job
	results chan Result

	visited map[string]bool

	mu sync.Mutex
	wg sync.WaitGroup
}

func New(config *Config) *Crawler {
	return &Crawler{
		config:  config,
		client:  &http.Client{},
		jobs:    make(chan Job, min(config.WorkerCount*128, 1024)),
		results: make(chan Result, min(config.WorkerCount*64, 512)),
		visited: make(map[string]bool),
	}
}

func (c *Crawler) Run(ctx context.Context) []Product {
	productIndex := make(map[string]int)
	var products []Product

	for i := 0; i < c.config.WorkerCount; i++ {
		go c.worker(ctx)
	}

	c.queueIfNew(c.config.InitialURL, 0)

	go func() {
		c.wg.Wait()
		close(c.jobs)
		close(c.results)
	}()

	for result := range c.results {
		if result.Page.URL == "" {
			c.wg.Done()
			continue
		}

		for _, product := range result.Page.Products {
			if product.ProductURL == "" {
				continue
			}

			if idx, exists := productIndex[product.ProductURL]; exists {
				products[idx] = product
				continue
			}

			productIndex[product.ProductURL] = len(products)
			products = append(products, product)
		}

		for _, link := range result.Page.Links {
			c.queueIfNew(link, result.Job.Depth+1)
		}

		c.wg.Done()
	}

	return products
}

func (c *Crawler) worker(ctx context.Context) {
	for job := range c.jobs {
		page := c.fetchAndParse(ctx, job)
		c.results <- Result{Job: job, Page: page}
	}
}

func (c *Crawler) queueIfNew(link string, depth int) {
	if link == "" {
		return
	}

	if depth > c.config.MaxDepth {
		return
	}

	c.mu.Lock()
	if c.visited[link] {
		c.mu.Unlock()
		return
	}
	c.visited[link] = true
	c.mu.Unlock()

	c.wg.Add(1)
	c.jobs <- Job{URL: link, Depth: depth}
}

func (c *Crawler) fetchAndParse(ctx context.Context, job Job) Page {
	baseURL, err := url.Parse(job.URL)
	if err != nil {
		fmt.Println(err)
		return Page{}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, job.URL, nil)
	if err != nil {
		fmt.Println(err)
		return Page{}
	}

	req.Header.Set("User-Agent", "crawling go")

	resp, err := c.client.Do(req)
	if err != nil {
		fmt.Println(err)
		return Page{}
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		fmt.Println(err)
		return Page{}
	}

	links := extractListingLinks(doc, baseURL)
	products := []Product(nil)
	if isCategoryPage(baseURL) {
		products = extractProducts(doc, baseURL)
	}

	return Page{URL: job.URL, Links: links, Products: products}
}
