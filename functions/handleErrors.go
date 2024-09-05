package functions

import (
	"fmt"
	"html/template"
	"net/http"
)

type HandleErrors struct {
	ErrorNum int
	ErrorTxt string
}

func MessageError(w http.ResponseWriter, r *http.Request, code int, errmsg string) {
	w.WriteHeader(code)
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		fmt.Println("HTTP status 500: Internal Server Error!")
		return
	}
	DataError := HandleErrors{ErrorNum: code, ErrorTxt: errmsg}
	er := tmpl.Execute(w, DataError)
	if er != nil {
		fmt.Println("HTTP status 500: Internal Server Error!")
		return
	}
}
