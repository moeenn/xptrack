package controller

import (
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

type ExpensesPageArgs struct {
	Total   string
	Page    string
	Entries []EntryDto
}

type SummaryPageArgs struct {
	Page          string
	ExpensesTotal string
	IncomeTotal   string
	Diff          string
}
