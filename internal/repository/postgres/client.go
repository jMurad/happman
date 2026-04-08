package postgres

import (
	"database/sql"
	"happman/internal/domain"
)

type ClientRepo struct {
	db *sql.DB
}

func NewClientRepo(db *sql.DB) *ClientRepo {
	return &ClientRepo{db: db}
}

func (r *ClientRepo) Save(c domain.Client) error {
	_, err := r.db.Exec(
		"INSERT INTO clients (id, uuid) VALUES ($1, $2)",
		c.ID, c.UUID,
	)
	return err
}

func (r *ClientRepo) All() ([]domain.Client, error) {
	rows, err := r.db.Query("SELECT id, uuid FROM clients")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.Client

	for rows.Next() {
		var c domain.Client
		rows.Scan(&c.ID, &c.UUID)
		result = append(result, c)
	}

	return result, nil
}
