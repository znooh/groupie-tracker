package handlers

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
)

type ErrorData struct {
	StatusCode   int
	ErrorType    string
	ErrorMessage string
}

func ErrorHandler(w http.ResponseWriter, statusCode int, errorType, message string) {
	data := ErrorData{
		StatusCode:   statusCode,
		ErrorType:    errorType,
		ErrorMessage: message,
	}

	tmpl, err := template.ParseFiles("templates/error.html", "templates/partials.html")
	if err != nil {
		http.Error(w, message, statusCode)
		fmt.Println("Error loading error page:", err)
		return
	}

	var buf bytes.Buffer

	err = tmpl.Execute(&buf, data)
	if err != nil {
		http.Error(w, message, statusCode)
		fmt.Println("Error executing error page:", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	w.Write(buf.Bytes())
}
