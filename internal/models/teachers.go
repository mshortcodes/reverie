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
