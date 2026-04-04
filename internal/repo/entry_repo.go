package repo

import (
	"errors"
	"time"
	"xptrack/internal/models"
)

type EntryRepo struct {
	Repo
}

const listEntriesQuery string = `
	select * from entries e
	where (:kind is null or e.kind = :kind) and
	      (:month_start is null or e.created_at between :month_start and :month_end)
	order by e.created_at desc
`

type ListEntriesArgs struct {
	MonthStart *string           `db:"month_start"`
	MonthEnd   *string           `db:"month_end"`
	Kind       *models.EntryKind `db:"kind"`
}

func (r *EntryRepo) ListEntries(args ListEntriesArgs) ([]*models.Entry, error) {
	rows, err := r.Db.NamedQuery(listEntriesQuery, args)
	if err != nil {
		r.Logger.Error("failed to list entries", "error", err.Error())
		return nil, errors.New("failed to list entries")
	}

	defer rows.Close()
	result := []*models.Entry{}
	for rows.Next() {
		var entry models.Entry
		if err := rows.StructScan(&entry); err != nil {
			r.Logger.Error("failed to read entry", "error", err.Error())
			return nil, errors.New("failed to read entries")
		}

		entry.CreatedAtTime, err = time.Parse(time.DateTime, entry.CreatedAt)
		if err != nil {
			r.Logger.Error("unexpected time format on entry", "entry_id", entry.Id, "error", err.Error())
			return nil, errors.New("failed to read entries")
		}

		result = append(result, &entry)
	}

	return result, nil
}

const createEntryQuery string = `
	insert into entries (id, title, amount, kind, created_at)
	values (:id, :title, :amount, :kind, :created_at)
`

func (r *EntryRepo) CreateEntry(entry models.Entry) error {
	_, err := r.Db.NamedExec(createEntryQuery, entry)
	if err != nil {
		r.Logger.Error("failed to create entry", "error", err.Error())
		return errors.New("failed to create entry")
	}

	return nil
}

const updateEntryQuery string = `
	update entries
	set title = :title,
		amount = :amount,
	where id = :id
`

func (r *EntryRepo) UpdateEntry(entry models.Entry) error {
	_, err := r.Db.NamedExec(updateEntryQuery, entry)
	if err != nil {
		r.Logger.Error("failed to update entry", "error", err.Error())
		return errors.New("failed to update entry")
	}

	return nil
}

const deleteEntryQuery string = `
	delete from entries
	where id = :id
`

type DeleteEntryArgs struct {
	Id string `db:"id"`
}

func (r *EntryRepo) DeleteEntry(args DeleteEntryArgs) error {
	_, err := r.Db.NamedExec(deleteEntryQuery, args)
	if err != nil {
		r.Logger.Error("failed to delete entry", "error", err.Error())
		return errors.New("failed to delete entry")
	}

	return nil
}
