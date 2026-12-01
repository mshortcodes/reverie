package models

import "database/sql"

type Participant struct {
	ID         int
	Name       string
	Age        int
	Email      string
	Instrument string
	Song       string
	Composer   string
}

type ParticipantModel struct {
	DB *sql.DB
}
