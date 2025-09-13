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

	tmpl, err = template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatalf("Error loading template: %v", err)
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/generator", generatorHandler)
	http.HandleFunc("/ascii-art", asciiArtHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	fmt.Println("Server running at http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w,"index.html", nil) // just show the template with no data yet
}

func generatorHandler(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w, "generator.html", nil)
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
		Text string
		Banner string
        Result string
    }{
		Text: text,
		Banner: artStyle,
        Result: out,
    }

    err = tmpl.ExecuteTemplate(w, "generator.html", data)
    if err != nil {
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }
}
