package controller

import (
	"html/template"
	"log/slog"
	"net/http"
)

type Controller struct {
	Logger *slog.Logger
	Views  *template.Template
}

func (c *Controller) Render(w http.ResponseWriter, templateName string, data any) {
	err := c.Views.ExecuteTemplate(w, templateName, data)
	if err != nil {
		c.Logger.Error("failed to execute template", "template", templateName, "error", err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}
