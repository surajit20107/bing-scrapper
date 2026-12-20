package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	proxy := flag.String("proxy", os.Getenv("PROXY_URL"), "optional HTTP proxy URL, e.g. http://user:pass@host:port")
	pages := flag.Int("pages", 1, "number of Bing result pages to fetch (about 10 results per page)")
	query := flag.String("query", "github surajit20107", "search query")
	flag.Parse()

	if *query == "" {
		log.Println("query must not be empty")
		os.Exit(1)
	}

	if *pages < 1 {
		log.Println("pages must be 1 or more")
		os.Exit(1)
	}

	var proxyArg interface{}
	if *proxy != "" {
		proxyArg = *proxy
	}

	results, err := bingScrape(*query, "en", proxyArg, *pages, 10, 10)
	if err != nil {
		log.Println("Error searching Bing:", err)
		os.Exit(1)
	}
	if len(results) == 0 {
		log.Println("No results found")
		os.Exit(1)
	}
	for _, res := range results {
		fmt.Printf("%d. %s\n   %s\n   %s\n", res.ResultRank, res.ResultTitle, res.ResultURL, res.ResultDesc)
	}
}
