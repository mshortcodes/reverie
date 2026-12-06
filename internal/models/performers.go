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

func (m *PerformerModel) List() ([]Performer, error) {
	query := `SELECT * FROM performers`

	rows, err := m.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	performers := []Performer{}

	for rows.Next() {
		var p Performer
		err := rows.Scan(&p.ID, &p.Name, &p.Age, &p.Email, &p.Instrument, &p.Song, &p.Composer)
		if err != nil {
			return nil, err
		}
		performers = append(performers, p)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return performers, nil
}

func (m *PerformerModel) Delete(id int) error {
	query := `DELETE FROM performers WHERE id = ?`

	_, err := m.DB.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}

func (m *PerformerModel) Get(id int) (Performer, error) {
	query := `SELECT * FROM performers WHERE id = ?`

	var p Performer

	err := m.DB.QueryRow(query, id).Scan(&p.ID, &p.Name, &p.Age, &p.Email, &p.Instrument, &p.Song, &p.Composer)
	if err != nil {
		return Performer{}, err
	}

	return p, nil
}
