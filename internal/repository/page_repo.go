package repository

import (
	"database/sql"
	"log"

	"concurrent-web-crawler/internal/models"
)

type PageRepository struct {
	DB *sql.DB
}

func NewPageRepository(db *sql.DB) *PageRepository {
	return &PageRepository{DB: db}
}

func (r *PageRepository) Save(p models.Page) error {
	query := `
	INSERT INTO pages (url, status_code, title, word_count, fetched_at)
	VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.DB.Exec(query, p.URL, p.StatusCode, p.Title, p.WordCount, p.FetchedAt)
	if err != nil {
		log.Printf("Error inserting page %s: %v", p.URL, err)
	}
	return err
}

func (r *PageRepository) All() ([]models.Page, error) {
	rows, err := r.DB.Query("SELECT id, url, status_code, title, word_count, fetched_at FROM pages")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pages []models.Page
	for rows.Next() {
		var p models.Page
		if err := rows.Scan(&p.ID, &p.URL, &p.StatusCode, &p.Title, &p.WordCount, &p.FetchedAt); err != nil {
			return nil, err
		}
		pages = append(pages, p)
	}
	return pages, nil
}
