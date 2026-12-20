package main

import (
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

func buildGoogleUrl(searchTerm, countryCode, langCode string, pages, count int) ([]string, error) {
	toScrape := []string{}
	searchTerm = strings.Trim(searchTerm, "")
	searchTerm = strings.Replace(searchTerm, " ", "+", -1)
	if googleBase, found := GoogleDomains[countryCode]; found {
		for i := 0; i < pages; i++ {
			start := i * count
			scrapeUrl := fmt.Sprintf("%s%s&num=%d&hl=%s&start=%d&filter=0", googleBase, searchTerm, count, langCode, start)
			toScrape = append(toScrape, scrapeUrl)
		}
	} else {
		err := fmt.Errorf("country (%s) is currently not supportd", countryCode)
		return nil, err
	}

	return toScrape, nil
}

func getScrapeClient(proxyString interface{}) *http.Client {
	switch v := proxyString.(type) {
	case string:
		proxyUrl, _ := url.Parse(v)
		return &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyUrl)}}
	default:
		return &http.Client{}
	}
}

func googleResultParsing(res *http.Response, counter int) ([]SearchResult, error) {
	doc, err := goquery.NewDocumentFromResponse(res)
	if err != nil {
		return nil, err
	}

	results := []SearchResult{}
	sel := doc.Find("div.g")
	if sel.Length() == 0 {
		return nil, fmt.Errorf("no result HTML found (Google likely blocked the request or requires JavaScript)")
	}
	counter = counter + 1 // same as counter++

	for i := range sel.Nodes {
		item := sel.Eq(i)
		linkTag := item.Find("a").First()
		link, _ := linkTag.Attr("href")
		link = strings.Trim(link, " ")
		// Unwrap Google redirect links like /url?q=https://example.com
		if strings.HasPrefix(link, "/url?") {
			if u, err := url.Parse(link); err == nil {
				link = u.Query().Get("q")
			}
		}
		titleTag := item.Find("h3").First()
		title := titleTag.Text()
		descTag := item.Find("div.VwiC3b, span.st").First()
		desc := descTag.Text()

		if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
			result := SearchResult{
				ResultRank:  counter,
				ResultURL:   link,
				ResultTitle: title,
				ResultDesc:  desc,
			}

			results = append(results, result)
			counter = counter + 1 // same as counter++
		}
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("result page had no parsable links (Google may have blocked the request)")
	}

	return results, nil
}

func scrapeClientRequest(searchURL string, proxyString interface{}) (*http.Response, error) {
	baseClient := getScrapeClient(proxyString)
	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", RandomUserAgent())

	res, err := baseClient.Do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		res.Body.Close() // close the response since not returning it
		var err error = fmt.Errorf("scraper received a non-200 status code (%d), suggesting a ban", res.StatusCode)
		return nil, err
	}

	return res, nil
}

func googleScrape(searchTerm, contryCode, langCode string, proxyString interface{}, pages, count, sleepTimer int) ([]SearchResult, error) {
	var resultCounter int = 0
	results := []SearchResult{}

	googlePages, err := buildGoogleUrl(searchTerm, contryCode, langCode, pages, count)
	if err != nil {
		return nil, err
	}

	for _, page := range googlePages {
		res, err := scrapeClientRequest(page, proxyString)
		if err != nil {
			return nil, err
		}

		data, err := googleResultParsing(res, resultCounter)
		if err != nil {
			return nil, err
		}

		resultCounter = resultCounter + len(data)

		for _, result := range data {
			results = append(results, result)
		}
		time.Sleep(time.Duration(sleepTimer) * time.Second)
	}

	return results, nil
}
