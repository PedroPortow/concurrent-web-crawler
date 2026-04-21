package crawler

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

type Config struct {
	InitialURL  string
	MaxDepth    int
	WorkerCount int
}

type Crawler struct {
	config  *Config
	visited map[string]bool
}

func New(config *Config) *Crawler {
	return &Crawler{config, make(map[string]bool)}
}

func (c *Crawler) Run() {
	c.fetch(c.config.InitialURL, 0)
}

// func (c *Crawler) worker(results chan<- string) {
// 	for url := range results {
// 		c.fetch(url)
// 	}
// }

func (c *Crawler) fetch(pageURL string, depth int) {
	if depth > c.config.MaxDepth {
		return
	}

	if c.visited[pageURL] {
		return
	}
	c.visited[pageURL] = true

	baseURL, err := url.Parse(pageURL)
	if err != nil {
		fmt.Println(err)
		return
	}

	req, err := http.NewRequest("GET", pageURL, nil)

	if err != nil {
		fmt.Println(err)
		return
	}

	req.Header.Set("User-agent", "crawling go")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return
	}

	node, err := c.parse(string(body))
	if err != nil {
		fmt.Println(err)
		return
	}

	title := extractTitle(node)
	links := extractLinks(node, baseURL)

	fmt.Println("LEVEL DA RECURSAO -> %i", depth)
	fmt.Println(title)
	fmt.Println(len(links))
	for _, link := range links {
		c.fetch(link, depth+1)
	}

}

func extractTitle(node *html.Node) string {
	var title string
	var walk func(*html.Node)

	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "title" {
			title = node.FirstChild.Data
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)
	return title
}

func extractLinks(node *html.Node, baseURL *url.URL) []string {
	var links []string
	var walk func(*html.Node)

	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "a" {
			for _, a := range node.Attr {
				if a.Key == "href" {
					link, ok := normalizeLink(a.Val, baseURL)
					if ok {
						links = append(links, link)
					}
					break
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)
	return links
}

func normalizeLink(rawLink string, baseURL *url.URL) (string, bool) {
	rawLink = strings.TrimSpace(rawLink)
	if rawLink == "" {
		return "", false
	}

	parsedLink, err := url.Parse(rawLink)
	if err != nil {
		return "", false
	}

	resolvedLink := baseURL.ResolveReference(parsedLink)
	resolvedLink.Fragment = ""

	if resolvedLink.Scheme != "http" && resolvedLink.Scheme != "https" {
		return "", false
	}

	if resolvedLink.Host != baseURL.Host {
		return "", false
	}

	return resolvedLink.String(), true
}

func (c *Crawler) parse(body string) (*html.Node, error) {
	node, err := html.Parse(strings.NewReader(body))

	if err != nil {
		return nil, err
	}

	return node, nil
}
