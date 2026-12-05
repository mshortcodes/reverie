package models

import "database/sql"

type Teacher struct {
	ID         int
	Name       string
	Instrument string
	Bio        string
	Image      string
}

type TeacherModel struct {
	DB *sql.DB
}

func (m *TeacherModel) List() ([]Teacher, error) {
	query := `SELECT * FROM teachers`

	rows, err := m.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teachers := []Teacher{}

	for rows.Next() {
		var t Teacher
		err := rows.Scan(&t.ID, &t.Name, &t.Instrument, &t.Bio, &t.Image)
		if err != nil {
			return nil, err
		}
		teachers = append(teachers, t)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return teachers, nil
}

func (m *TeacherModel) Get(id int) (Teacher, error) {
	query := `SELECT * FROM teachers WHERE id = ?`

	var t Teacher

	err := m.DB.QueryRow(query, id).Scan(&t.ID, &t.Name, &t.Instrument, &t.Bio, &t.Image)
	if err != nil {
		return Teacher{}, err
	}

	return t, nil
}
