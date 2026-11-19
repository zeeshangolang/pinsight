package model

import (
	"database/sql"
	"fmt"

	pgvec "github.com/pgvector/pgvector-go"
)

type Posts struct {
	Id         int
	Title      string
	Dis        string
	Embeddings []uint8
	ImageLink  string
}

type PostModel struct {
	DB *sql.DB
}

func (m *PostModel) GetLatest() ([]*Posts, error) {

	query := `SELECT id, title, descr, imagelink, embeddings FROM posts`

	rows, err := m.DB.Query(query)
	if err != nil {
		fmt.Print(err)
		return nil, err
	}

	defer rows.Close()

	results := []*Posts{}
	for rows.Next() {

		row := &Posts{}

		err := rows.Scan(&row.Id, &row.Title, &row.Dis, &row.ImageLink, &row.Embeddings)
		if err != nil {

			return nil, err
		}
		results = append(results, row)

	}

	return results, nil
}

func (m *PostModel) INsertPost(title, disc, ImageLink string, EMbedding []float32) (int, error) {

	var id int
	query := `INSERT INTO posts (title, descr, imagelink, embeddings) Values ($1, $2, $3, $4) RETURNING id`

	vec := pgvec.NewVector(EMbedding)
	result := m.DB.QueryRow(query, title, disc, ImageLink, vec)

	err := result.Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil

}
