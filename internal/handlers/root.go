package handlers

import (
	"html/template"
	"imerudi/web"
	"log/slog"
	"net/http"
)

type PageDate struct {
	Title string
}

func RootHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file, err := web.Templates.ReadFile("templates/index.html")
		if err != nil {
			http.Error(w, "internal Server Error", http.StatusInternalServerError)
			slog.Error("Error reading template", "error", err)
			return
		}

		tmpl := template.Must(template.New("index.html").Parse(string(file)))

		data := PageDate{
			Title: "Imerudi",
		}
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			slog.Error("Error executing template", "error", err)
		}
	}
}
