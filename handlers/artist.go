package handlers

import (
	"errors"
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
		if errors.Is(err, api.ErrArtistNotFound) {
			ErrorHandler(w, http.StatusNotFound,
				"Artist Not Found", "We couldn't find an artist with that ID.")
			return
		}
		ErrorHandler(w, http.StatusBadGateway,
			"Bad Gateway", "Unable to load the artist's details right now. Please try again later.")
		return
	}

	tmpl, err := template.New("artist.html").Funcs(templateFuncs).ParseFiles("templates/artist.html", "templates/partials.html")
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
