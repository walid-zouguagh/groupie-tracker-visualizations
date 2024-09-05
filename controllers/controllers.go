package controllers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"groupie-tracker/data"
	"groupie-tracker/functions"
)

func homePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		functions.MessageError(w, r, http.StatusNotFound, "HTTP status 404: Page Not Found!")
		return
	}
	art := []data.Artist{}
	if functions.GetDataArtists("https://groupietrackers.herokuapp.com/api/artists", &art) != nil {
		functions.MessageError(w, r, http.StatusInternalServerError, "HTTP status 500: Internal Server Error!")
		return
	}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		functions.MessageError(w, r, http.StatusInternalServerError, "HTTP status 500: Internal Server Error!")
		return
	}

	errorExecute := tmpl.Execute(w, art)
	if errorExecute != nil {
		fmt.Println(errorExecute)
		functions.MessageError(w, r, http.StatusInternalServerError, "HTTP status 500: Internal Server Error!")
		return
	}
}

func artistPage(w http.ResponseWriter, r *http.Request) {
	id := strings.Trim(r.URL.Path, "/artistPage/")
	nubid, err := strconv.Atoi(id)
	if err != nil {
		functions.MessageError(w, r, http.StatusBadRequest, "HTTP status 404: Page Not Found!")
		return
	}
	// if nubid < 1 || nubid > 52 {
	// 	functions.MessageError(w, r, http.StatusNotFound, "HTTP status 404: Page Not Found!")
	// 	return
	// }
	art := data.Data{}
	var wg sync.WaitGroup

	fetch := func(url string, data any) {
		defer wg.Done()
		functions.GetDataArtists(url, data)
	}
	wg.Add(4)

	go fetch(fmt.Sprintf("https://groupietrackers.herokuapp.com/api/artists/%d", nubid), &art.Artist)
	go fetch(fmt.Sprintf("https://groupietrackers.herokuapp.com/api/locations/%d", nubid), &art.Location)
	go fetch(fmt.Sprintf("https://groupietrackers.herokuapp.com/api/dates/%d", nubid), &art.Date)
	go fetch(fmt.Sprintf("https://groupietrackers.herokuapp.com/api/relation/%d", nubid), &art.Relation)
	wg.Wait()
	if art.Artist.Id == 0 || art.Location.Id == 0 || art.Date.Id == 0 || art.Relation.Id == 0 {
		functions.MessageError(w, r, http.StatusNotFound, "HTTP status 404: Page Not Found!")
		return
	}
	if art.Artist.Id == 21 {
		functions.MessageError(w, r, http.StatusInternalServerError, "HTTP status 500: shoof shi shwiya l dik jiih")
		return
	}
	tmpl, err := template.ParseFiles("templates/data.html")
	if err != nil {
		functions.MessageError(w, r, http.StatusInternalServerError, "HTTP status 500: Internal Server Error!")
		return
	}
	errExecute := tmpl.Execute(w, art)
	if errExecute != nil {
		fmt.Println(errExecute)
		functions.MessageError(w, r, http.StatusInternalServerError, "HTTP status 500: Internal Server Error!")
		return
	}
}


func HandlerControllers() {
	http.HandleFunc("/", homePage)
	http.HandleFunc("/artistPage/", artistPage)
	fileserver := http.FileServer(http.Dir("./static/"))
	http.Handle("/static/", http.StripPrefix("/static", functions.Handlefileserver(fileserver)))
	fmt.Println("http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
