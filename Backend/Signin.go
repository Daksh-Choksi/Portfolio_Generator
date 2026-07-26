package main

import (
	"context"
	"encoding/json"
	"net/http"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

type Userlogin struct {
	Username string
	Password string
}

type Password_From_db struct {
	Password string
}

func Signin(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		coll := client.Database("db").Collection("Users")
		var userlogin Userlogin
		json.NewDecoder(r.Body).Decode(&userlogin)
		opts := options.FindOne().SetProjection(bson.D{
			{Key: "password", Value: 1},
		})
		var password_from_db Password_From_db
		err := coll.FindOne(context.TODO(), bson.D{{Key: "username", Value: userlogin.Username}}, opts).Decode(&password_from_db)
		if err != nil {
			panic(err)
		}
		err = bcrypt.CompareHashAndPassword([]byte(password_from_db.Password), []byte(userlogin.Password))
		if err != nil {
			if err == bcrypt.ErrMismatchedHashAndPassword {
				http.Error(w, "Wrong", http.StatusConflict)
				return
			} else {
				panic(err)
			}
		}
		json.NewEncoder(w).Encode(true)
	}
}
