package crawler

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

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

func extractListingLinks(doc *goquery.Document, baseURL *url.URL) []string {
	if isHomePage(baseURL) {
		return extractCategoryLinks(doc, baseURL)
	}

	if isCategoryPage(baseURL) {
		return extractCategoryPaginationLinks(doc, baseURL)
	}

	return nil
}

func extractProducts(doc *goquery.Document, baseURL *url.URL) []Product {
	var products []Product

	doc.Find("article.product_pod").Each(func(_ int, s *goquery.Selection) {
		product := Product{
			Title:        extractProductTitle(s),
			ProductURL:   extractSelectionLink(s.Find("h3 a").First(), "href", baseURL),
			ImageURL:     extractSelectionLink(s.Find(".image_container img").First(), "src", baseURL),
			Price:        normalizeWhitespace(s.Find(".price_color").First().Text()),
			Availability: normalizeWhitespace(s.Find(".instock.availability").First().Text()),
			Rating:       extractProductRating(s),
		}

		if product.ProductURL == "" {
			return
		}

		products = append(products, product)
	})

	return products
}

func extractSelectionLink(s *goquery.Selection, attr string, baseURL *url.URL) string {
	value, ok := s.Attr(attr)
	if !ok {
		return ""
	}

	link, ok := normalizeLink(value, baseURL)
	if !ok {
		return ""
	}

	return link
}

func extractProductTitle(s *goquery.Selection) string {
	title, ok := s.Find("h3 a").First().Attr("title")
	if ok {
		return normalizeWhitespace(title)
	}

	return normalizeWhitespace(s.Find(".image_container img").First().AttrOr("alt", ""))
}

func extractProductRating(s *goquery.Selection) string {
	for _, className := range strings.Fields(s.Find(".star-rating").First().AttrOr("class", "")) {
		if className != "star-rating" {
			return className
		}
	}

	return ""
}

func normalizeWhitespace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func isHomePage(currentURL *url.URL) bool {
	return currentURL.Path == "" || currentURL.Path == "/" || currentURL.Path == "/index.html"
}

func isCategoryPage(currentURL *url.URL) bool {
	return strings.Contains(currentURL.Path, "/catalogue/category/")
}

func extractCategoryLinks(doc *goquery.Document, baseURL *url.URL) []string {
	var links []string
	seen := make(map[string]struct{})

	doc.Find(".side_categories ul li ul li a[href]").Each(func(_ int, s *goquery.Selection) {
		href, ok := s.Attr("href")
		if !ok {
			return
		}

		link, ok := normalizeLink(href, baseURL)
		if !ok {
			return
		}

		if _, exists := seen[link]; exists {
			return
		}

		seen[link] = struct{}{}
		links = append(links, link)
	})

	return links
}

func extractCategoryPaginationLinks(doc *goquery.Document, baseURL *url.URL) []string {
	if !strings.HasSuffix(baseURL.Path, "/index.html") {
		return nil
	}

	totalPages := extractTotalPages(doc)
	if totalPages <= 1 {
		return nil
	}

	basePath, ok := categoryBasePath(baseURL.Path)
	if !ok {
		return nil
	}

	links := make([]string, 0, totalPages-1)
	for pageNumber := 2; pageNumber <= totalPages; pageNumber++ {
		pageURL := *baseURL
		pageURL.Path = fmt.Sprintf("%spage-%d.html", basePath, pageNumber)
		pageURL.RawQuery = ""
		pageURL.Fragment = ""
		links = append(links, pageURL.String())
	}

	return links
}

func extractTotalPages(doc *goquery.Document) int {
	current := normalizeWhitespace(doc.Find(".pager .current").First().Text())
	if current == "" {
		return 1
	}

	fields := strings.Fields(current)
	for i := 0; i < len(fields)-1; i++ {
		if fields[i] == "of" {
			totalPages, err := strconv.Atoi(fields[i+1])
			if err == nil && totalPages > 0 {
				return totalPages
			}
		}
	}

	return 1
}

func categoryBasePath(path string) (string, bool) {
	if !strings.Contains(path, "/catalogue/category/") {
		return "", false
	}

	if strings.HasSuffix(path, "/index.html") {
		return strings.TrimSuffix(path, "index.html"), true
	}

	pageMarker := strings.LastIndex(path, "/page-")
	if pageMarker == -1 {
		return "", false
	}

	return path[:pageMarker+1], true
}
