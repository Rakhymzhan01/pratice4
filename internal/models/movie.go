package models

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

type Movie struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Year        int      `json:"year"`
	Rating      float64  `json:"rating"`
	Genre       string   `json:"genre"`
	Director    string   `json:"director"`
	Actors      []string `json:"actors"`
	Description string   `json:"description"`
}

func (m *Movie) Scan(rows *sql.Rows) error {
	var actorsJSON []byte
	err := rows.Scan(&m.ID, &m.Title, &m.Year, &m.Rating, &m.Genre, &m.Director, &actorsJSON, &m.Description)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(actorsJSON, &m.Actors); err != nil {
		return fmt.Errorf("error unmarshaling actors: %v", err)
	}

	return nil
}

func (m *Movie) GetActorsJSON() ([]byte, error) {
	return json.Marshal(m.Actors)
}
