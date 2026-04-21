package crawler

import (
	"net/url"
	"strings"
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
