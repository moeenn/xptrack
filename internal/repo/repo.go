package repo

import (
	"log/slog"

	"github.com/jmoiron/sqlx"
)

type Repo struct {
	Db     *sqlx.DB
	Logger *slog.Logger
}
