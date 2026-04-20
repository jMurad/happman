package postgres

import (
	"database/sql"
	"happman/internal/domain"
)

type VlessRepo struct {
	db *sql.DB
}

func NewVlessRepo(db *sql.DB) *VlessRepo {
	return &VlessRepo{db: db}
}

func (r *VlessRepo) Save(c domain.Vless) error {
	_, err := r.db.Exec(
		"INSERT INTO clients (id, uuid) VALUES ($1, $2)",
		c.ID, c.UUID,
	)
	return err
}

func (r *VlessRepo) All() ([]domain.Vless, error) {
	rows, err := r.db.Query("SELECT id, uuid FROM clients")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.Vless

	for rows.Next() {
		var c domain.Vless
		rows.Scan(&c.ID, &c.UUID)
		result = append(result, c)
	}

	return result, nil
}
