package main

import (
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"sqlite/internal/controller"
	"sqlite/internal/database.go"
	"sqlite/internal/repo"

	_ "modernc.org/sqlite"
)

const dbFile string = "./site.db"

func run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	db, err := database.Connect(dbFile)
	if err != nil {
		return err
	}
	defer db.Close()

	views, err := template.ParseGlob("./views/*/*.html")
	if err != nil {
		return fmt.Errorf("failed to load views: %w", err)
	}

	baseRepo := repo.Repo{Db: db, Logger: logger}
	entryRepo := repo.EntryRepo{Repo: baseRepo}

	baseController := controller.Controller{Logger: logger, Views: views}
	entryController := controller.EntryController{Controller: baseController, EntryRepo: &entryRepo}

	mux := http.NewServeMux()
	{
		fs := http.FileServer(http.Dir("./public"))
		mux.Handle("/public/", http.StripPrefix("/public", fs))
		entryController.Register(mux)
	}

	server := &http.Server{
		Addr:    "0.0.0.0:3000",
		Handler: mux,
	}

	logger.Info("starting server")
	return server.ListenAndServe()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err.Error())
		os.Exit(1)
	}
}
