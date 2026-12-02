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
