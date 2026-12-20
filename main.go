package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	results, err := googleScrape("surajit jana", "com", "en", nil, 1, 30, 10)
	if err != nil {
		log.Println("Error searching google:", err)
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
