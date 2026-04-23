package main

import (
	"html/template"
	"log"
	"net/http"
)

type PageData struct {
	Title         string
	Company       string
	TotalProjects int
	Projects      []string
	Description   string
	Image         string
}

func main() {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			NotFoundHandler(w, r)
			return
		}
		HomeHandler(w, r)
	})
	mux.HandleFunc("/profile", ProfileHandler)
	mux.HandleFunc("/projects", ProjectsHandler)

	log.Println("Server running at localhost:8080")
	http.ListenAndServe(":8080", LoggingMiddleware(mux)) // 4 digit terakhir NPM
}

func renderTemplate(w http.ResponseWriter, page string, data PageData) {
	files := []string{
		"templates/layout.html",
		"templates/" + page + ".html",
	}

	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, page, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title:   "Home",
		Company: "LePKom",
	}
	renderTemplate(w, "home", data)
}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title:       "Profile",
		Image:       "static/logo-lepkom.png",
		Company:     "LePKom",
		Description: "Lembaga Pengembangan Komputer (LePKom) is a course institute that facilitates courses/provisioning for competency tests for students.",
	}
	renderTemplate(w, "profile", data)
}

func ProjectsHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title: "Our Projects",
		Projects: []string{
			"Web Development System",
			"Mobile App Dashboard",
			"Project Management System",
		},
	}
	data.TotalProjects = len(data.Projects)
	renderTemplate(w, "projects", data)
}

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	renderTemplate(w, "404", PageData{
		Title: "Page Not Found",
	})
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println("Request:", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
