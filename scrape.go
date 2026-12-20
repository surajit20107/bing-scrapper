package main

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type SearchResult struct {
	ResultRank  int
	ResultTitle string
	ResultURL   string
	ResultDesc  string
}

func buildBingUrl(searchTerm, langCode string, pages, count int) []string {
	toScrape := []string{}
	q := url.QueryEscape(searchTerm)
	for i := 0; i < pages; i++ {
		first := i*count + 1
		scrapeUrl := fmt.Sprintf("https://www.bing.com/search?q=%s&count=%d&first=%d&setlang=%s", q, count, first, langCode)
		toScrape = append(toScrape, scrapeUrl)
	}
	return toScrape
}

func getScrapeClient(proxyString interface{}) (*http.Client, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	switch v := proxyString.(type) {
	case string:
		v = strings.TrimSpace(v)
		if v == "" {
			return client, nil
		}
		if !strings.Contains(v, "://") {
			v = "http://" + v
		}
		proxyUrl, err := url.Parse(v)
		if err != nil {
			return nil, fmt.Errorf("invalid proxy URL: %w", err)
		}
		if proxyUrl.Scheme != "http" && proxyUrl.Scheme != "https" {
			return nil, fmt.Errorf("unsupported proxy scheme %q (use http or https)", proxyUrl.Scheme)
		}
		if proxyUrl.Host == "" {
			return nil, fmt.Errorf("proxy URL has no host")
		}
		client.Transport = &http.Transport{Proxy: http.ProxyURL(proxyUrl)}
		return client, nil
	default:
		return client, nil
	}
}

// parseBingLink turns a Bing redirect link into the real result URL.
func parseBingLink(link string) string {
	link = strings.TrimSpace(link)
	if strings.HasPrefix(link, "/") {
		link = "https://www.bing.com" + link
	}
	u, err := url.Parse(link)
	if err != nil {
		return link
	}
	if strings.Contains(u.Host, "bing.com") && strings.HasPrefix(u.Path, "/ck/a") {
		v := u.Query().Get("u")
		if strings.HasPrefix(v, "a1") {
			if decoded, err := base64.RawURLEncoding.DecodeString(v[2:]); err == nil {
				return string(decoded)
			}
		}
	}
	return link
}

func bingResultParsing(res *http.Response, counter int) ([]SearchResult, error) {
	doc, err := goquery.NewDocumentFromResponse(res)
	if err != nil {
		return nil, err
	}

	results := []SearchResult{}
	sel := doc.Find("li.b_algo")
	if sel.Length() == 0 {
		return nil, fmt.Errorf("no result HTML found (Bing likely blocked the request)")
	}

	for i := range sel.Nodes {
		item := sel.Eq(i)
		// Desktop layout: <h2><a href=...>. Mobile layout: <div class="b_algoheader"><a href=...><h2>.
		linkTag := item.Find("h2 a").First()
		if linkTag.Length() == 0 {
			linkTag = item.Find(".b_algoheader a").First()
		}
		link, _ := linkTag.Attr("href")
		link = parseBingLink(link)
		title := linkTag.Text()
		desc := item.Find("p").First().Text()

		if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
			counter = counter + 1
			results = append(results, SearchResult{
				ResultRank:  counter,
				ResultURL:   link,
				ResultTitle: title,
				ResultDesc:  desc,
			})
		}
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("result page had no parsable links (Bing may have blocked the request)")
	}

	return results, nil
}

func scrapeClientRequest(searchURL string, proxyString interface{}) (*http.Response, error) {
	baseClient, err := getScrapeClient(proxyString)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", RandomUserAgent())
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	res, err := baseClient.Do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		res.Body.Close() // close the response since not returning it
		return nil, fmt.Errorf("scraper received a non-200 status code (%d), suggesting a ban", res.StatusCode)
	}

	return res, nil
}

func bingScrape(searchTerm, langCode string, proxyString interface{}, pages, count, sleepTimer int) ([]SearchResult, error) {
	var resultCounter int = 0
	results := []SearchResult{}
	seen := map[string]bool{}

	searchPages := buildBingUrl(searchTerm, langCode, pages, count)

	for i, page := range searchPages {
		res, err := scrapeClientRequest(page, proxyString)
		if err != nil {
			if len(results) > 0 {
				return results, nil
			}
			return nil, err
		}

		data, err := bingResultParsing(res, resultCounter)
		res.Body.Close()
		if err != nil {
			if len(results) > 0 {
				return results, nil
			}
			return nil, err
		}

		for _, item := range data {
			if seen[item.ResultURL] {
				continue
			}
			seen[item.ResultURL] = true
			resultCounter++
			item.ResultRank = resultCounter
			results = append(results, item)
		}

		if i < len(searchPages)-1 {
			time.Sleep(time.Duration(sleepTimer) * time.Second)
		}
	}

	return results, nil
}
