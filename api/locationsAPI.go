package api

import (
	"encoding/json"
)

type ArtistLocations struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
}

type Locations struct {
	Index []ArtistLocations `json:"index"`
}

func FetchLocationsData(url string) (ArtistLocations, error) {
	var locations ArtistLocations
	respbyte, err := FetchAPIdata(url)
	if err != nil {
		return locations, err
	}

	err = json.Unmarshal(respbyte, &locations)
	if err != nil {
		return locations, err
	}
	return locations, nil
}

func FetchAllArtistsLocationsData() (Locations, error) {
	url := "https://groupietrackers.herokuapp.com/api/locations"

	var AllLocations Locations
	respbyte, err := FetchAPIdata(url)
	if err != nil {
		return AllLocations, err
	}

	err = json.Unmarshal(respbyte, &AllLocations)

	if err != nil {
		return AllLocations, err
	}
	return AllLocations, nil
}
