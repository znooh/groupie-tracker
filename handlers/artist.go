package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"groupie-tracker/api"
)

func ArtistDetailsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorHandler(w, http.StatusMethodNotAllowed,
			"Method Not Allowed", "This page only accepts GET requests.")
		return
	}

	idStr := r.URL.Query().Get("id")

	if idStr == "" {
		ErrorHandler(w, http.StatusBadRequest,
			"Bad Request", "Artist ID is required.")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		ErrorHandler(w, http.StatusBadRequest,
			"Bad Request", "Invalid artist ID.")
		return
	}
	// TODO: Fetch artist details from API
	selectedArtist, err := api.FetchArtistDetailsByID(id)
	if err != nil {
		ErrorHandler(w, http.StatusBadGateway,
			"Bad Gateway", "Unable to load the artist's details right now. Please try again later.")
		return
	}
	//_ = id
	// end of fetching data
	tmpl, err := template.ParseFiles("templates/artist.html")
	if err != nil {
		ErrorHandler(w, http.StatusInternalServerError,
			"Internal Server Error", "Failed to parse template.")
		return
	}

	// TODO: Execute the template and pass artistDetails as its data
	//_ = tmpl
	err = tmpl.Execute(w, selectedArtist)
	if err != nil {
		ErrorHandler(w, http.StatusInternalServerError,
			"Internal Server Error", "The artist detail page could not be displayed.")
		return
	}

}
