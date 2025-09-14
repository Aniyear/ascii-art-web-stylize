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
	tmpl.ExecuteTemplate(w,"index.html", nil) 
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

	data := struct {
		Text string
		Banner string
		Result string
		Error string
	}{
		Text: text,
		Banner: artStyle,
	}

	if text == "" {
		data.Error = "Text input cannot be empty"
		tmpl.ExecuteTemplate(w, "generator.html", data)
		return 
	}

	if artStyle != "standard" && artStyle != "shadow" && artStyle != "thinkertoy" {
	    data.Error = "Banner not found or not chosen!"
		tmpl.ExecuteTemplate(w, "generator.html", data)
		return 
	}

	out, err := processor.ConvertAscii(text, artStyle)
    if err != nil {
        switch err.Error() {
        case "Invalid characters! Only latin characters allowed!":
			data.Error = err.Error()
        case "cannot read banner file":
			data.Error = err.Error()	
        default:
            data.Error = "Internal Server Error"
        }
		tmpl.ExecuteTemplate(w, "generator.html", data)
        return
    }

	data.Result = out


    err = tmpl.ExecuteTemplate(w, "generator.html", data)
    if err != nil {
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }
}
