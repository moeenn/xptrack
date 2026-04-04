package controller

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
	"xptrack/internal/models"
	"xptrack/internal/repo"

	"github.com/google/uuid"
)

type EntryController struct {
	Controller
	EntryRepo *repo.EntryRepo
}

func (c *EntryController) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /expenses", c.listExpensesPage)
	mux.HandleFunc("GET /income", c.listIncomePage)
	mux.HandleFunc("GET /summary", c.summaryPage)
	mux.HandleFunc("POST /add", c.addEntry)
	mux.HandleFunc("POST /remove", c.removeEntry)
	mux.HandleFunc("/", c.homeRedirect)
}

func (c *EntryController) homeRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/expenses", http.StatusFound)
}

func (c *EntryController) listExpensesPage(w http.ResponseWriter, r *http.Request) {
	kind := models.EntryKindExpense
	expenses, err := c.EntryRepo.ListEntries(repo.ListEntriesArgs{
		Kind: &kind,
	})

	if err != nil {
		c.Render(w, "error_page.html", nil)
		return
	}

	groupedEntries, total := groupEntriesByMonths(expenses)
	pageArgs := ExpensesPageArgs{
		Page:    "EXP",
		Total:   currencyFormatter.Sprintf("%d", total),
		Entries: groupedEntries,
	}

	c.Render(w, "expenses_page.html", pageArgs)
}

func (c *EntryController) listIncomePage(w http.ResponseWriter, r *http.Request) {
	kind := models.EntryKindIncome
	income, err := c.EntryRepo.ListEntries(repo.ListEntriesArgs{
		Kind: &kind,
	})

	if err != nil {
		c.Render(w, "error_page.html", nil)
		return
	}

	groupedEntries, total := groupEntriesByMonths(income)
	pageArgs := ExpensesPageArgs{
		Page:    "INC",
		Total:   currencyFormatter.Sprintf("%d", total),
		Entries: groupedEntries,
	}

	c.Render(w, "incomes_page.html", pageArgs)
}

func (c *EntryController) addEntry(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	kind := query.Get("kind")
	title := r.FormValue("title")
	amount := r.FormValue("amount")

	parsedAmount, err := strconv.Atoi(amount)
	if err != nil {
		c.Render(w, "error_page.html", nil)
		return
	}

	kindModel := models.EntryKind(kind)
	createdAt := time.Now()
	newEntry := models.Entry{
		Id:            uuid.NewString(),
		Amount:        int64(parsedAmount),
		Title:         title,
		Kind:          kindModel,
		CreatedAt:     createdAt.Format(time.DateTime),
		CreatedAtTime: createdAt,
	}

	if err := c.EntryRepo.CreateEntry(newEntry); err != nil {
		c.Logger.Error("failed to save new entry", "error", err.Error())
		c.Render(w, "error_page.html", nil)
		return
	}

	redirectUrl := "/expenses"
	if kindModel == models.EntryKindIncome {
		redirectUrl = "/income"
	}

	http.Redirect(w, r, redirectUrl, http.StatusFound)
}

func (c *EntryController) summaryPage(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	monthQ := query.Get("month")
	yearQ := query.Get("year")
	if monthQ == "" || yearQ == "" {
		now := time.Now()
		monthQ = fmt.Sprintf("%d", now.Month())
		yearQ = fmt.Sprintf("%d", now.Year())
	}

	// TODO: complete implementation.

	entries, err := c.EntryRepo.ListEntries(repo.ListEntriesArgs{
		Kind: nil,
	})

	if err != nil {
		c.Render(w, "error_page.html", nil)
		return
	}

	var totalExp int64
	var totalInc int64

	for _, entry := range entries {
		switch entry.Kind {
		case models.EntryKindExpense:
			totalExp += entry.Amount

		case models.EntryKindIncome:
			totalInc += entry.Amount
		}
	}

	diff := totalInc - totalExp
	pageArgs := SummaryPageArgs{
		Page:          "SUM",
		ExpensesTotal: currencyFormatter.Sprintf("%d", totalExp),
		IncomeTotal:   currencyFormatter.Sprintf("%d", totalInc),
		Diff:          currencyFormatter.Sprintf("%d", diff),
		SelectedMonth: fmt.Sprintf("%s-%02s", yearQ, monthQ),
	}

	c.Render(w, "summary_page.html", pageArgs)
}

func (c *EntryController) removeEntry(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	kind := r.FormValue("kind")

	err := c.EntryRepo.DeleteEntry(repo.DeleteEntryArgs{
		Id: id,
	})

	if err != nil {
		c.Logger.Error("failed to delete entry", "error", err.Error(), "id", id)
		c.Render(w, "error_page.html", nil)
		return
	}

	redirectUrl := "/expenses"
	if kind == "INC" {
		redirectUrl = "/income"
	}

	http.Redirect(w, r, redirectUrl, http.StatusFound)
}
