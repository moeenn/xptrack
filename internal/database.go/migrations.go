package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

const enablePragmasMigration string = `
    PRAGMA foreign_keys = ON;
    PRAGMA journal_mode = WAL;
    PRAGMA synchronous = NORMAL;
    PRAGMA cache_size = -64000;
`

const createUsersTableMigration string = `
    create table if not exists users (
        id varchar(40) primary key
        , email varchar(50) not null
        , name varchar(10) not null
        , created_at text not null default current_timestamp
        , constraint user_email_unique unique(email)
    );
`

const createEntryTableMigrations string = `
    create table if not exists entries (
        id varchar(40) primary key
        , title varchar(100) not null
        , amount integer not null
        , kind varchar(3) not null
        -- , user_id varchar(40) not null
        , created_at text not null default current_timestamp
        , constraint entry_amount_positive check (amount > 0)
        , constraint entry_kind_enum check (kind in ('INC', 'EXP'))
        -- , constraint entry_user_fk foreign key (user_id) references users (id) on delete cascade
    );
`

var migrations = []string{
	enablePragmasMigration,
	createUsersTableMigration,
	createEntryTableMigrations,
}

func runMigrations(db *sqlx.DB) error {
	for _, m := range migrations {
		if _, err := db.Exec(m, nil); err != nil {
			return fmt.Errorf("migrations failed: %w", err)
		}
	}

	return nil
}
