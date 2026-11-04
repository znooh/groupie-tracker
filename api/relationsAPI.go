package api

import (
	"encoding/json"
)

type ArtistRelations struct {
	ID            int               `json:"id"`
	DatesLocation map[string]string `json:"dateslocation"`
}

type Relations struct {
	Index ArtistRelations `json:"index"`
}

func FetchRelationsData(url string) (ArtistRelations, error) {
	var relations ArtistRelations
	respbyte, err := FetchAPIdata(url)
	if err != nil {
		return relations, err
	}

	err = json.Unmarshal(respbyte, &relations)
	if err != nil {
		return relations, err
	}
	return relations, nil
}

func FetchAllArtistsRelationsData() (Relations, error) {
	url := "https://groupietrackers.herokuapp.com/api/locations"

	var AllRelations Relations
	respbyte, err := FetchAPIdata(url)
	if err != nil {
		return AllRelations, err
	}

	err = json.Unmarshal(respbyte, &AllRelations)

	if err != nil {
		return AllRelations, err
	}
	return AllRelations, nil
}
