package checker

import (
	"net/http"
	"strings"
	"time"
)

func CheckLink(link string) string {
	fullURL := normalizeURL(link)

	client := http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Head(fullURL)
	if err != nil {
		return "not available"
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return "available"
	}

	return "not available"
}

func normalizeURL(link string) string {
	if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
		return link
	}
	return "https://" + link
}
