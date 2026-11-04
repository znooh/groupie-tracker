package api

import (
	"encoding/json"
)

type ArtistDates struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

type Dates struct {
	Index []ArtistDates `json:"index"`
}

func FetchDatesData(url string) (ArtistDates, error) {
	var Dates ArtistDates
	respbyte, err := FetchAPIdata(url)
	if err != nil {
		return Dates, err
	}

	err = json.Unmarshal(respbyte, &Dates)
	if err != nil {
		return Dates, err
	}
	return Dates, nil
}

func FetchAllArtistsDatesData() (Dates, error) {
	url := "https://groupietrackers.herokuapp.com/api/dates"

	var AllDates Dates
	respbyte, err := FetchAPIdata(url)
	if err != nil {
		return AllDates, err
	}

	err = json.Unmarshal(respbyte, &AllDates)

	if err != nil {
		return AllDates, err
	}
	return AllDates, nil
}
