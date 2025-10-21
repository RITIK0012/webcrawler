package models

import "time"

type Page struct {
	ID         int
	URL        string
	StatusCode int
	Title      string
	WordCount  int
	FetchedAt  time.Time
}
