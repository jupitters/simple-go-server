package main

import (
	"fmt"
	"net/http"
)

func formHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Fprintf(w, "Error parsing the form: %v", err)
		return
	}
	w.WriteHeader(200)
	w.Write([]byte("uhuuu"))
	name := r.FormValue("name")
	address := r.FormValue("address")

	fmt.Fprintf(w, "%v lives in %v", name, address)
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method Not Allowed!", 400)
		return
	}
	w.Write([]byte("Hello!!!!!"))
}
