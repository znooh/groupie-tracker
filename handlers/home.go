package handlers

import (
	"groupie-tracker/api"
	"html/template"
	"log"
	"net/http"
	"strings"
)

// maxQueryLength caps the search text so oversized input is ignored safely
const maxQueryLength = 100

// HomePageData is what the homepage template receives
type HomePageData struct {
	Artists []api.ArtistAPI // artists to display
	Query   string          // the cleaned search text ("" when not searching)
	Total   int             // number of artists in the full directory
}

// filterArtists returns the artists whose name contains query
// accounts for case-insensitive and partial matches
// An empty query returns everyone.
func filterArtists(artists []api.ArtistAPI, query string) []api.ArtistAPI {
	if query == "" {
		return artists
	}
	q := strings.ToLower(query)
	matches := []api.ArtistAPI{}
	for _, a := range artists {
		if strings.Contains(strings.ToLower(a.Name), q) {
			matches = append(matches, a)
		}
	}
	return matches
}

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

	// search: read ?q=, trim spaces and limit its length
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if runes := []rune(query); len(runes) > maxQueryLength {
		query = strings.TrimSpace(string(runes[:maxQueryLength]))
	}
	data := HomePageData{
		Artists: filterArtists(artists, query),
		Query:   query,
		Total:   len(artists),
	}

	tmpl, err := template.ParseFiles("templates/index.html", "templates/partials.html")
	if err != nil {
		ErrorHandler(w, http.StatusInternalServerError,
			"Internal Server Error", "The homepage could not be loaded.")
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		ErrorHandler(w, http.StatusInternalServerError,
			"Internal Server Error", "The homepage could not be displayed.")
		return
	}
}
