package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// ErrArtistNotFound is returned when no artist matches the requested ID
var ErrArtistNotFound = errors.New("artist not found")

type ArtistAPI struct {
	ID              int      `json:"id"`
	Name            string   `json:"name"`
	Image           string   `json:"image"`
	Members         []string `json:"members"`
	CreationDate    int      `json:"creationDate"`
	FirstAlbum      string   `json:"firstAlbum"`
	LocationsURL    string   `json:"locations"`
	ConcertDatesURL string   `json:"concertDates"`
	RelationsURL    string   `json:"relations"`
}

type ArtistDetails struct {
	Artist       ArtistAPI
	Locations    ArtistLocations
	ConcertDates ArtistDates
	Relations    ArtistRelations
}

var client = &http.Client{
		Timeout: 10 * time.Second,
	}

func FetchAPIdata(apiURL string) ([]byte, error) {
	// validate URL
	parsedURL, err := url.ParseRequestURI(apiURL)
	if err != nil {
		return nil, fmt.Errorf("Invalid API URL: %w", err)
	}

	// Allow HTTP only
	if parsedURL.Scheme != "https" {
		return nil, errors.New("Only HTTPS URLs are allowed")
	}
	// Allow only our API domain
	if parsedURL.Hostname() != "groupietrackers.01edu.ai" {
		return nil, errors.New("Unauthorized API domain")
	}
	resp, err := client.Get(apiURL)
	// this err in the HTTP request itself
	if err != nil {
		return nil, fmt.Errorf("Faild to connect to API: %w", err)
	}
	defer resp.Body.Close()

	// this an error from the API server side
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned unexpected status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Faild to read API Data: %w", err)
	}

	if len(body) == 0 {
		return nil, errors.New("API returned an empty response")
	}

	return body, nil
	// fmt.Println(string(body))
}

func FetchAllArtistsData() ([]ArtistAPI, error) {
	url := "https://groupietrackers.01edu.ai/api/artists"

	var artists []ArtistAPI
	respbyte, err := FetchAPIdata(url)
	if err != nil {
		return nil, fmt.Errorf("Error Fetching API Data: %w", err)
	}

	// Decode the API JSON data
	err = json.Unmarshal(respbyte, &artists)

	if err != nil {
		return nil, fmt.Errorf("Error decoding API Data: %w", err)
	}

	return artists, nil
}

func FetchArtistDetailsByID(id int) (ArtistDetails, error) {
	var artistDetails ArtistDetails
	var artists []ArtistAPI

	artists, err := FetchAllArtistsData()
	if err != nil {
		return artistDetails, fmt.Errorf("Error Fetching API Data: %w", err)
	}

	// search for the selected artist by the ID
	var found bool
	for _, a := range artists {
		if a.ID == id {
			artistDetails.Artist = a
			found = true
			break
		}
	}

	if !found {
		return artistDetails, fmt.Errorf("artist with ID %d: %w", id, ErrArtistNotFound)
	}

	// the artists Location
	artistDetails.Locations, err = FetchLocationsData(artistDetails.Artist.LocationsURL)
	if err != nil {
		return artistDetails, fmt.Errorf("Error Fetching API Data: %w", err)
	}

	// get the concert Dates
	artistDetails.ConcertDates, err = FetchDatesData(artistDetails.Artist.ConcertDatesURL)
	if err != nil {
		return artistDetails, fmt.Errorf("Error Fetching API Data: %w", err)
	}

	// get the Relations Data
	artistDetails.Relations, err = FetchRelationsData(artistDetails.Artist.RelationsURL)
	if err != nil {
		return artistDetails, fmt.Errorf("Error Fetching API Data: %w", err)
	}

	return artistDetails, nil
}
