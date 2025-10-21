package main

import (
	"fmt"
	"time"

	"concurrent-web-crawler/internal/crawler"
	"concurrent-web-crawler/internal/db"
	"concurrent-web-crawler/internal/repository"
	"concurrent-web-crawler/internal/util"
)

func main() {
	database := db.Connect()
	repo := repository.NewPageRepository(database)
	rate := util.NewTickerRateLimiter(5) 
	c := crawler.NewCrawler(5, rate, repo, 2)

	start := time.Now()
	c.Start("https://www.google.com/")
	fmt.Printf("Crawl completed in %v\n", time.Since(start))
}
