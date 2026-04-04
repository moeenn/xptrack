package controller

import (
	"fmt"
	"xptrack/internal/models"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var currencyFormatter = message.NewPrinter(language.English)

type EntryDto struct {
	Id        string
	Title     string
	Amount    string
	Kind      string
	CreatedAt string
}

func entryDtoFromModel(entry *models.Entry) EntryDto {
	return EntryDto{
		Id:        entry.Id,
		Title:     entry.Title,
		Amount:    currencyFormatter.Sprintf("%d", entry.Amount),
		Kind:      string(entry.Kind),
		CreatedAt: entry.CreatedAt,
	}
}

type MonthyEntry struct {
	Month   string
	Entries []EntryDto
}

type ExpensesPageArgs struct {
	Total   string
	Page    string
	Entries []MonthyEntry
}

type SummaryPageArgs struct {
	Page          string
	SelectedMonth string // format: 2006-03
	ExpensesTotal string
	IncomeTotal   string
	Diff          string
}

func groupEntriesByMonths(entries []*models.Entry) ([]MonthyEntry, int64) {
	var total int64
	grouped := make(map[string][]EntryDto)

	for _, exp := range entries {
		total += exp.Amount
		dto := entryDtoFromModel(exp)
		month := fmt.Sprintf("%d - %s", exp.CreatedAtTime.Year(), exp.CreatedAtTime.Month())

		if found, ok := grouped[month]; !ok {
			grouped[month] = []EntryDto{dto}
		} else {
			grouped[month] = append(found, dto)
		}
	}

	groupedEntries := make([]MonthyEntry, len(grouped))
	i := 0
	for month, entries := range grouped {
		groupedEntries[i] = MonthyEntry{
			Month:   month,
			Entries: entries,
		}
		i++
	}

	return groupedEntries, total
}
