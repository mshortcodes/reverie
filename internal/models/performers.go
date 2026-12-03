package models

import "database/sql"

type Performer struct {
	ID         int
	Name       string
	Age        int
	Email      string
	Instrument string
	Song       string
	Composer   string
}

type PerformerModel struct {
	DB *sql.DB
}

func (m *PerformerModel) Create(p Performer) (int, error) {
	query := `INSERT INTO performers (name, age, email, instrument, song, composer)
	VALUES (?, ?, ?, ?, ?, ?)`

	res, err := m.DB.Exec(query, p.Name, p.Age, p.Email, p.Instrument, p.Song, p.Composer)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}
