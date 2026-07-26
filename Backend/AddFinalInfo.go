package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type EducationStruct struct {
	Institute string `json:"institute"`
	Start     string `json:"start"`
	End       string `json:"end"`
}

type FinalInfo struct {
	FullName  string            `json:"fullname"`
	ShortBio  string            `json:"shortbio"`
	Tagline   string            `json:"tagline"`
	LongBio   string            `json:"longbio"`
	Skills    string            `json:"skills"`
	Education []EducationStruct `json:"education"`
	Email     string            `json:"email"`
	LinkedIn  string            `json:"linkedin"`
	GitHub    string            `json:"github"`
}

func AddFinalInfo(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		mongo_id, err := bson.ObjectIDFromHex(r.URL.Query().Get("mongo_id"))
		if err != nil {
			panic(err)
		}
		coll := client.Database("db").Collection("Users")
		var finalinfo FinalInfo
		json.NewDecoder(r.Body).Decode(&finalinfo)
		_, err = coll.UpdateOne(context.TODO(), bson.D{{Key: "_id", Value: mongo_id}}, bson.M{"$set": finalinfo})
		if err != nil {
			panic(err)
		}
		json.NewEncoder(w).Encode("The user has been updated successfully!")
	}
}

func AddImage(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		mongo_id, err := bson.ObjectIDFromHex(r.URL.Query().Get("mongo_id"))
		if err != nil {
			panic(err)
		}
		coll := client.Database("db").Collection("Users")
		file, header, err := r.FormFile("profilePic")
		if err != nil {
			panic(err)
		}
		defer file.Close()
		os.MkdirAll("./uploads", os.ModePerm)
		savePath := filepath.Join("./uploads", header.Filename)
		out, err := os.Create(savePath)
		if err != nil {
			panic(err)
		}
		defer out.Close()
		io.Copy(out, file)
		profilePath := "/uploads/" + header.Filename
		_, err = coll.UpdateOne(context.TODO(), bson.D{{Key: "_id", Value: mongo_id}}, bson.M{"$set": bson.M{"ProfilePic": profilePath}})
		if err != nil {
			panic(err)
		}
		json.NewEncoder(w).Encode(profilePath)
	}
}
