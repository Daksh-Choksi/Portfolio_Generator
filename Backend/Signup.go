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

type User struct {
	Username    string
	Password    string
	GitUsername string
	FullName    string `json:"fullname"`
}

type UserPassConvert struct {
	Username    string
	Password    string
	GitUsername string
	FullName    string
}

type Struct_return_from_db struct {
	Object_id   bson.ObjectID `bson:"_id" json:"mongodb_id"`
	Username    string        `bson:"username" json:"username"`
	GitUsername string        `bson:"gitusername" json:"gitusername"`
	FullName    string        `json:"fullname" bson:"fullname"`
}

func Signup(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		coll := client.Database("db").Collection("Users")
		var user User
		json.NewDecoder(r.Body).Decode(&user)
		hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			panic(err)
		}
		var userpassconvert UserPassConvert
		userpassconvert.Username = user.Username
		userpassconvert.Password = string(hash)
		userpassconvert.GitUsername = user.GitUsername
		userpassconvert.FullName = user.FullName
		_, err = coll.InsertOne(context.TODO(), userpassconvert)
		if err != nil {
			if writeErr, ok := err.(mongo.WriteException); ok {
				for _, we := range writeErr.WriteErrors {
					if we.Code == 11000 {
						http.Error(w, "Username already exists", http.StatusConflict)
						return
					}
				}
			}
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		var struct_return_from_db Struct_return_from_db
		opts := options.FindOne().SetProjection(bson.D{
			{Key: "username", Value: 1},
			{Key: "_id", Value: 1},
			{Key: "gitusername", Value: 1},
			{Key: "fullname", Value: 1},
		})
		err = coll.FindOne(context.TODO(), bson.D{{Key: "username", Value: user.Username}, {Key: "gitusername", Value: user.GitUsername}}, opts).Decode(&struct_return_from_db)
		if err != nil {
			panic(err)
		}
		json.NewEncoder(w).Encode(struct_return_from_db)
	}
}
