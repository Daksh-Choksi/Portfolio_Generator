package main

import (
	"encoding/json"
	"net/http"
)

type GitUsername struct {
	Gitusername string `json:"gitusername"`
}

func Github_requests(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	defer r.Body.Close()
	var gitusername GitUsername
	json.NewDecoder(r.Body).Decode(&gitusername)
	Url := "https://api.github.com/users/" + gitusername.Gitusername
	resp, err := http.Get(Url)
	if resp.StatusCode == 404 {
		json.NewEncoder(w).Encode(false)
	} else {
		json.NewEncoder(w).Encode(true)
	}
	if err != nil {
		panic(err)
	}
}
