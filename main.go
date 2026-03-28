package main

import (
	"html/template"
	"net/http"
)

func response(w http.ResponseWriter, r *http.Request) {
	Tmpl, _ := template.ParseFiles("./static/index.html")
	Tmpl.Execute(w, nil)
}

func main() {
	http.HandleFunc("/", response)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))
	_ = http.ListenAndServe(":8080", nil)
}
