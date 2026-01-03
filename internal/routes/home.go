package routes

import (
	"html/template"
	"net/http"
)

func HomeHandler(deps Dependencies, tmpl *template.Template) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if err := tmpl.Execute(writer, nil); err != nil {
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
}
