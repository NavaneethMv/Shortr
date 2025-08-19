package main

import (
	"fmt"
	"log"
	"nav/shortr/utils"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(writer http.ResponseWriter, req *http.Request) {
		fmt.Fprintln(writer, "Working")
	})

	http.HandleFunc("/shorten", func(writer http.ResponseWriter, req *http.Request) {
		url := req.FormValue("url")
		shortCode := utils.GetShortCode()
		shortUrl := fmt.Sprintf("http://localhost:8080/r/%s", shortCode)
		log.Println("Shortened URL: ", shortUrl)
		log.Println("Original URL: ", url)
		utils.SaveEntry(url, shortCode)
	})

	http.HandleFunc("/r/{shorten_url}", func(writer http.ResponseWriter, req *http.Request) {
		code := req.PathValue("shorten_url")
		original_url, err := utils.GetEntry(code)
		if err != nil {
			log.Println("Error retrieving entry from database:", err)
			http.Error(writer, "URL not found", http.StatusNotFound)
			return
		}

		fmt.Println("Original URL: ", original_url)
		http.Redirect(writer, req, original_url, http.StatusPermanentRedirect)
	})

	log.Println("Http server starting!!")
	utils.InitializeDataBase()
	http.ListenAndServe(":8080", nil)
}
