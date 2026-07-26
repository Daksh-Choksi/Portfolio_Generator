package main

import (
	"context"
	"encoding/json"
	"net/http"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type GitUsernameUser struct {
	Gitusername string `json:"gitusername"`
}

type Access_Token struct {
	Accesstoken string `bson:"accesstoken"`
}

type Gitrepo struct {
	Rep_Name     string `json:"name"`
	Full_Name    string `json:"full_name"`
	Html_Url     string `json:"html_url"`
	Description  string `json:"description"`
	TechStackUrl string `json:"languages_url"`
}

type GitRepoWithTechStack struct {
	Rep_Name    string `json:"name"`
	Full_Name   string `json:"full_name"`
	Html_Url    string `json:"html_url"`
	Description string `json:"description"`
	Techstack   map[string]int
}

type Manualrepo struct {
	Project_Name string `json:"name" bson:"rep_name"`
	Description  string `json:"description" bson:"description"`
	Url          string `json:"url" bson:"html_url"`
	Techstack    string `json:"techstack" bson:"techstack"`
}

func UserChoice(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		coll := client.Database("db").Collection("Users")
		var gitusernameuser GitUsernameUser
		json.NewDecoder(r.Body).Decode(&gitusernameuser)
		var accesstoken Access_Token
		err := coll.FindOne(context.TODO(), bson.D{{Key: "gitusername", Value: gitusernameuser.Gitusername}}, options.FindOne().SetProjection(bson.D{{Key: "accesstoken", Value: 1}})).Decode(&accesstoken)
		if err != nil {
			panic(err)
		}
		Url := "https://api.github.com/users/" + gitusernameuser.Gitusername + "/repos"
		req, err := http.NewRequest("GET", Url, nil)
		if err != nil {
			panic(err)
		}
		req.Header.Set("Authorization", "Bearer "+accesstoken.Accesstoken)
		req.Header.Set("Accept", "application/json")
		Client := &http.Client{}
		resp, err := Client.Do(req)
		if err != nil {
			panic(err)
		}
		defer resp.Body.Close()
		var gitrepo = []Gitrepo{}
		json.NewDecoder(resp.Body).Decode(&gitrepo)
		var gitreposwithteckstack = []GitRepoWithTechStack{}
		for _, repo := range gitrepo {
			Url = repo.TechStackUrl
			req, err = http.NewRequest("GET", Url, nil)
			if err != nil {
				panic(err)
			}
			req.Header.Set("Accept", "application/json")
			req.Header.Set("Authorization", "Bearer "+accesstoken.Accesstoken)
			Client = &http.Client{}
			resp1, err := Client.Do(req)
			if err != nil {
				panic(err)
			}
			defer resp1.Body.Close()
			var TechStack = map[string]int{}
			json.NewDecoder(resp1.Body).Decode(&TechStack)
			gitrepowithtechstack := GitRepoWithTechStack{
				Rep_Name:    repo.Rep_Name,
				Full_Name:   repo.Full_Name,
				Html_Url:    repo.Html_Url,
				Description: repo.Description,
				Techstack:   TechStack,
			}
			gitreposwithteckstack = append(gitreposwithteckstack, gitrepowithtechstack)
		}
		json.NewEncoder(w).Encode(gitreposwithteckstack)
	}
}

func SaveUserChoice(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		var repos []GitRepoWithTechStack
		json.NewDecoder(r.Body).Decode(&repos)
		coll := client.Database("db").Collection("Users")
		mongo_id := r.URL.Query().Get("mongo_id")
		mongoObjectId, err := bson.ObjectIDFromHex(mongo_id)
		if err != nil {
			panic(err)
		}
		_, err = coll.UpdateOne(context.TODO(), bson.D{{Key: "_id", Value: mongoObjectId}}, bson.M{"$set": bson.M{"repos": repos}})
		if err != nil {
			panic(err)
		}
		json.NewEncoder(w).Encode("The user has been updated successfully")
	}
}

func SaveManualUserChoice(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		var manualrepo []Manualrepo
		json.NewDecoder(r.Body).Decode(&manualrepo)
		mongo_id := r.URL.Query().Get("mongo_id")
		_id, err := bson.ObjectIDFromHex(mongo_id)
		if err != nil {
			panic(err)
		}
		coll := client.Database("db").Collection("Users")
		_, err = coll.UpdateOne(context.TODO(), bson.D{{Key: "_id", Value: _id}}, bson.M{"$set": bson.M{"repos": manualrepo}})
		if err != nil {
			panic(err)
		}
		json.NewEncoder(w).Encode("The user has been updated successfully")
	}
}
