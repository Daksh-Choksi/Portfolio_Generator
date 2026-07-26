package main

import (
	"net/http"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

func ChooseRepoLogin(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
	}
}
