package main

import (
	"context"
	"fmt"
	"net/http"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"google.golang.org/genai"
)

type ModelResponse struct {
	Modelresponse string `json:"response"`
	Done          bool   `json:"done"`
}

type BioAndTag struct {
	Bio string
	Tag string
}

type Bio struct {
	Bio string
}

// AutomateFields will automate the field according to the string that is provided.
// Please make sure that the string has to have '-' and then the "%s" in the end after the prompt
// Example - "Hello - %s"
func AutomateFields(promptString string, ClientAI *genai.Client, client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		mongo_id := r.URL.Query().Get("mongo_id")
		mongo_idobject, err := bson.ObjectIDFromHex(mongo_id)
		if err != nil {
			panic(err)
		}
		manual_bool := r.URL.Query().Get("manual")
		coll := client.Database("db").Collection("Users")
		var repos any
		if manual_bool == "true" {
			repos = []Manualrepo{}
		} else {
			repos = []GitRepoWithTechStack{}
		}
		err = coll.FindOne(context.TODO(), bson.D{{Key: "_id", Value: mongo_idobject}}, options.FindOne().SetProjection(bson.D{{Key: "repos", Value: 1}})).Decode(&repos)
		if err != nil {
			panic(err)
		}
		prompt := fmt.Sprintf(promptString, repos)
		stream := ClientAI.Models.GenerateContentStream(context.TODO(), "gemini-2.5-flash", genai.Text(prompt), nil)
		for chunk, err := range stream {
			if err != nil {
				panic(err)
			}
			part := chunk.Candidates[0].Content.Parts[0]
			fmt.Fprintf(w, "%s", part.Text)
			w.(http.Flusher).Flush()
		}
	}
}

func PullAutomatedInfoBio(client *mongo.Client, ClientAI *genai.Client) http.HandlerFunc {
	httpfunction := AutomateFields("Can you generate a bio for a portfolio website for this user, don't insert github links and don't add that this is a possible response, just give the response. Don't have to include education skills, certifications and references, it is just a bio for a user. Try to include the projects, but not in list format. Basically, give the bio for the user summarising what they are good at, what they know and a bit about their projects and experience and you can beyond that as well, generate one that is about 300 words - %s", ClientAI, client)
	return httpfunction
}

func PullAutomatedInfoTag(client *mongo.Client, ClientAI *genai.Client) http.HandlerFunc {
	httpfunction := AutomateFields("Can you generate a short role line (like AI/ML developer | web Developer | developer) for this user, just give back the response and don't add the name - %s", ClientAI, client)
	return httpfunction
}

func PullAutomatedInfoShortBio(client *mongo.Client, ClientAI *genai.Client) http.HandlerFunc {
	httpfunction := AutomateFields("Can you generate a short bio for the user of around 80-100 words, don't insert github links and don't add that this is a possible response, just give the response. Don't have to include education skills, certifications and references - %s", ClientAI, client)
	return httpfunction
}

func PullAutomatedInfoSkills(client *mongo.Client, ClientAI *genai.Client) http.HandlerFunc {
	httpfunction := AutomateFields("Can you generate a skills section for the user, you can also add several other common skills that you think the user has, including hard and soft skills, give them in bullet points format, and do not include that is a possible response or here is a generated skills section explicitly, just start with the response - %s", ClientAI, client)
	return httpfunction
}
