package main

import (
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"xptrack/internal/controller"
	"xptrack/internal/database.go"
	"xptrack/internal/repo"

	_ "modernc.org/sqlite"
)

//go:embed views
var templateFiles embed.FS

//go:embed public
var publicFiles embed.FS

const dbFile string = "./site.db"

func run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	db, err := database.Connect(dbFile)
	if err != nil {
		return err
	}
	defer db.Close()

	views, err := template.ParseFS(templateFiles, "views/*/*.html")
	if err != nil {
		return fmt.Errorf("failed to load views: %w", err)
	}

	baseRepo := repo.Repo{Db: db, Logger: logger}
	entryRepo := repo.EntryRepo{Repo: baseRepo}

	baseController := controller.Controller{Logger: logger, Views: views}
	entryController := controller.EntryController{Controller: baseController, EntryRepo: &entryRepo}

	mux := http.NewServeMux()
	{
		// fs := http.FileServer(http.Dir("./public"))
		// mux.Handle("/public/", http.StripPrefix("/public", fs))
		mux.Handle("/public/", http.FileServer(http.FS(publicFiles)))
		entryController.Register(mux)
	}

	address := "0.0.0.0:3000"
	server := &http.Server{
		Addr:    address,
		Handler: mux,
	}

	logger.Info("starting server", "address", address)
	return server.ListenAndServe()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err.Error())
		os.Exit(1)
	}
}
