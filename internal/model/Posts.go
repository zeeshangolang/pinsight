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

func (m *PostModel) GetembeddingsFromaPost(id int) ([]uint8, error) {

	var embeddings []uint8
	query := `SELECT embeddings FROM posts WHERE id = $1`

	err := m.DB.QueryRow(query, id).Scan(&embeddings)
	if err != nil {
		fmt.Print("error at scanning")
		return nil, err
	}
	return embeddings, nil
}

func (m *PostModel) GetPostS(embeddings []uint8) ([]*Posts, error) {

	query := `SELECT id, title, descr, imagelink, embeddings FROM posts ORDER
	BY embeddings <-> $1 LIMIT 6`

	rows, err := m.DB.Query(query, embeddings)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []*Posts{}
	for rows.Next() {

		p := &Posts{}

		err := rows.Scan(&p.Id, &p.Title, &p.Dis, &p.ImageLink, &p.Embeddings)
		if err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, nil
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
