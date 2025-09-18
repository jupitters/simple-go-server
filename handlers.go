package main

import "net/http"

func formHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(200)
	w.Write([]byte("oi"))
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method Not Allowed!", 400)
		return
	}
	w.Write([]byte("Hello!!!!!"))
}
