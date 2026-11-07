package handlers

import (
	"groupie-tracker/api"
	"html/template"
	"net/http"
	"strconv"
)

func ArtistDetailsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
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
	selectedArtist, err := api.FetchArtistDetailsByID(id)
	if err != nil {
		ErrorHandler(w, http.StatusBadGateway,
			"Bad Gateway", "Unable to load the artist's details right now. Please try again later.")
		return
	}

	tmpl, err := template.ParseFiles("templates/artist.html")
	if err != nil {
		ErrorHandler(w, http.StatusInternalServerError,
			"Internal Server Error", "Failed to parse template.")
		return
	}

	err = tmpl.Execute(w, selectedArtist)
	if err != nil {
		ErrorHandler(w, http.StatusInternalServerError,
			"Internal Server Error", "The artist detail page could not be displayed.")
		return
	}

}
