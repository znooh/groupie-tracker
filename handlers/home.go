package handlers

import (
	"html/template"
	"net/http"
	"log"
	"groupie-tracker/api"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorHandler(w, http.StatusMethodNotAllowed,
			"Method Not Allowed", "This page only accepts GET requests.")
		return
	}

	if r.URL.Path != "/" {
		ErrorHandler(w, http.StatusNotFound,
			"Page Not Found", "The page you requested does not exist.")
		return
	}
	
	// fetch API data of all artists
	artists, err := api.FetchAllArtistsData()
	if err != nil {
		log.Printf("ERROR: Faild to fetch Artists: %v", err)
		ErrorHandler(w, http.StatusBadGateway,
			"Bad Gateway", "Something went wrong! Try again later")
		return
	}
	// end -----------------------

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		ErrorHandler(w, http.StatusInternalServerError,
			"Internal Server Error", "The homepage could not be loaded.")
		return
	}

	err = tmpl.Execute(w, artists)
	if err != nil {
		ErrorHandler(w, http.StatusInternalServerError,
			"Internal Server Error", "The homepage could not be displayed.")
		return
	}
}
