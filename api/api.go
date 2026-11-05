package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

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

func FetchAPIdata(url string) ([]byte, error) {
	resp, err := http.Get(url)
	// this err in the HTTP request itself
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// this an error from the API server side
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Error Fetching API Data: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
	// fmt.Println(string(body))
}

func FetchAllArtistsData() ([]ArtistAPI, error) {
	url := "https://groupietrackers.01edu.ai/api/artists"

	var artists []ArtistAPI
	respbyte, err := FetchAPIdata(url)
	if err != nil {
		fmt.Println("Error in fetching")
		return nil, err
	}

	// Decode the API JSON data
	err = json.Unmarshal(respbyte, &artists)

	if err != nil {
		fmt.Println("Error in Decoding")
		return nil, err
	}

	// replace inaproperate image
	/*
		nameToReplace := "Xyz"
		for i := range artists {
			if artists[i].Name == nameToReplace {
				artists[i].Image = "/static/images/replacementImage.png"
			}
		}*/
	//--------------------------
	return artists, nil
}

func FetchArtistDetailsByID(id int) (ArtistDetails, error) {
	var artistDetails ArtistDetails
	var artists []ArtistAPI

	artists, err := FetchAllArtistsData()
	if err != nil {
		fmt.Println(err)
		return artistDetails, err
	}

	// search for the selected artist by the ID
	var found bool
	for _, a := range artists {
		for a.ID == id {
			artistDetails.Artist = a
			found = true
			break
		}
	}

	if !found {
		return artistDetails, fmt.Errorf("Could not find the selected artist")
	}

	// the artists Location
	artistDetails.Locations, err = FetchLocationsData(artistDetails.Artist.LocationsURL)
	if err != nil {
		return artistDetails, fmt.Errorf("Could not find Artist Details")
	}

	// get the concert Dates
	artistDetails.ConcertDates, err = FetchDatesData(artistDetails.Artist.ConcertDatesURL)
	if err != nil {
		return artistDetails, fmt.Errorf("Could not find Artist Details")
	}

	// get the Relations Data
	artistDetails.Relations, err = FetchRelationsData(artistDetails.Artist.RelationsURL)
	if err != nil {
		return artistDetails, fmt.Errorf("Could not find Artist Details")
	}

	return artistDetails, nil
}
