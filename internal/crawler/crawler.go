package crawler

import (
	"context"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"concurrent-web-crawler/internal/models"
	"concurrent-web-crawler/internal/repository"
)

type Crawler struct {
	workers  int
	repo     *repository.PageRepository
	rate     <-chan time.Time
	maxDepth int
	visited  sync.Map
	jobs     chan job
	wg       sync.WaitGroup
}

type job struct {
	url   string
	depth int
}

func NewCrawler(workers int, rate <-chan time.Time, repo *repository.PageRepository, maxDepth int) *Crawler {
	return &Crawler{
		workers:  workers,
		rate:     rate,
		repo:     repo,
		maxDepth: maxDepth,
		jobs:     make(chan job, 1000),
	}
}

func (c *Crawler) Start(base string) {
	for i := 0; i < c.workers; i++ {
		c.wg.Add(1)
		go c.worker(i + 1)
	}

	c.jobs <- job{url: base, depth: 0}
	c.wg.Wait()
	close(c.jobs)
}

func (c *Crawler) worker(id int) {
	defer c.wg.Done()
	client := http.DefaultClient

	for j := range c.jobs {
		select {
		case <-c.rate:
		}

		if _, loaded := c.visited.LoadOrStore(j.url, true); loaded {
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		req, _ := http.NewRequestWithContext(ctx, "GET", j.url, nil)
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Worker %d: request failed for %s: %v", id, j.url, err)
			continue
		}
		defer resp.Body.Close()

		doc, err := goquery.NewDocumentFromReader(resp.Body)
		if err != nil {
			log.Printf("Worker %d: parse failed for %s: %v", id, j.url, err)
			continue
		}

		page := models.Page{
			URL:        j.url,
			StatusCode: resp.StatusCode,
			Title:      strings.TrimSpace(doc.Find("title").Text()),
			WordCount:  len(strings.Fields(doc.Text())),
			FetchedAt:  time.Now(),
		}

		_ = c.repo.Save(page)

		if j.depth < c.maxDepth {
			doc.Find("a").Each(func(i int, s *goquery.Selection) {
				if href, exists := s.Attr("href"); exists && strings.HasPrefix(href, "http") {
					c.jobs <- job{url: href, depth: j.depth + 1}
				}
			})
		}
	}
}
