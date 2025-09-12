package main

import (
	"ascii-art/processor"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

var tmpl *template.Template

func main() {
	var err error
	tmpl, err = template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("Error loading template: %v", err)
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiArtHandler)

	fmt.Println("Server running at http://localhost:8080/ascii-art/")
	http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl.Execute(w, nil) // just show the template with no data yet
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	artStyle := r.FormValue("banner")

	if text == "" {
		http.Error(w, "Text input cannot be empty", http.StatusBadRequest)
		return
	}

	if artStyle != "standard" && artStyle != "shadow" && artStyle != "thinkertoy" {
	    http.Error(w, "Banner not found", http.StatusNotFound)
	    return
	}

	out, err := processor.ConvertAscii(text, artStyle)
    if err != nil {
        // Теперь можно разруливать разные ошибки
        switch err.Error() {
        case "Invalid characters!":
            http.Error(w, err.Error(), http.StatusBadRequest)
        case "cannot read banner file":
            http.Error(w, err.Error(), http.StatusInternalServerError)
        default:
            http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        }
        return
    }

    data := struct {
        Result string
    }{
        Result: out,
    }

    // Рендерим шаблон
    err = tmpl.Execute(w, data)
    if err != nil {
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }
}
