package main

import (
	"log"
	"net/http"
	"groupie-tracker/api"
	"groupie-tracker/handlers"
	"fmt"
)

func main() {
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/artist", handlers.ArtistDetailsHandler)

	// add for testing Detailed page only
	// this should be in the details page handler
	id := 1
	selectedArtist, err := api.FetchArtistDetailsByID(id)
	if err != nil {
		fmt.Println(err)
		fmt.Println("Error in detalis")
		return
	}
	fmt.Println(selectedArtist)

	// end--------------------------

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
}
