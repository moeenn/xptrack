package models

import "time"

type User struct {
	Id            string    `db:"id"`
	Email         string    `db:"email"`
	Name          string    `db:"name"`
	CreatedAt     string    `db:"created_at"`
	CreatedAtTime time.Time `db:"-"`
}

type EntryKind string

const (
	EntryKindIncome  EntryKind = "INC"
	EntryKindExpense EntryKind = "EXP"
)

type Entry struct {
	Id            string    `db:"id"`
	Title         string    `db:"title"`
	Amount        int64     `db:"amount"`
	Kind          EntryKind `db:"kind"`
	CreatedAt     string    `db:"created_at"`
	CreatedAtTime time.Time `db:"-"`
}
