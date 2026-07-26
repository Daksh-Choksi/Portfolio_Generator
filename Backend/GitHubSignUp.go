package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

type CodeSent struct {
	Code string `json:"code"`
}

type DataReturnWithAccessToken struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
}

type SessionID struct {
	Id          string    `bson:"_id"`
	ExpiresAt   time.Time `bson:"expires_at"`
	AccessToken string    `bson:"access_token"`
}

type Gitusername struct {
	Gitusername string `json:"login"`
}

type Credentials struct {
	SessionId   string `json:"sessionid"`
	Gitusername string `json:"gitusername"`
}

type GitUser struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	FullName    string `json:"fullname"`
	Gitusername string `json:"gitusername"`
	Sessionid   string `json:"sessionid"`
}

type GitUserwithAccessToken struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	FullName    string `json:"fullname"`
	Gitusername string `json:"gitusername"`
	Accesstoken string `json:"accesstoken"`
}

type AccessToken struct {
	AccessToken string `bson:"access_token"`
}

func GitHubSignUp(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := godotenv.Load()
		if err != nil {
			panic(err)
		}
		id := os.Getenv("Client_Id")
		state := os.Getenv("State")
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		url := "https://github.com/login/oauth/authorize?client_id=" + id + "&redirect_uri=http://localhost:5173/CodeExchange" + "&state=" + state
		http.Redirect(w, r, url, http.StatusFound)
	}
}

func AccessCodeExchangeSignUp(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := godotenv.Load()
		if err != nil {
			panic(err)
		}
		id := os.Getenv("Client_Id")
		secret := os.Getenv("Client_Secret")
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		coll := client.Database("db").Collection("SessionIds")
		var code CodeSent
		json.NewDecoder(r.Body).Decode(&code)
		fmt.Println(code.Code)
		Url := "https://github.com/login/oauth/access_token"
		data := url.Values{}
		data.Set("client_id", id)
		data.Set("client_secret", secret)
		data.Set("code", code.Code)
		data.Set("redirect_uri", "http://localhost:5173/GitSignup")
		req, err := http.NewRequest("POST", Url, strings.NewReader(data.Encode()))
		if err != nil {
			panic(err)
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		Client := &http.Client{}
		resp1, err := Client.Do(req)
		if err != nil {
			panic(err)
		}
		defer resp1.Body.Close()
		Bytes, err := io.ReadAll(resp1.Body)
		if err != nil {
			panic(err)
		}
		var datareturnwithaccesstoken DataReturnWithAccessToken
		err = json.Unmarshal(Bytes, &datareturnwithaccesstoken)
		if err != nil {
			panic(err)
		}
		fmt.Println(datareturnwithaccesstoken)
		fmt.Println(resp1.Status)
		session := SessionID{
			Id:          uuid.New().String(),
			ExpiresAt:   time.Now().Add(5 * time.Minute),
			AccessToken: datareturnwithaccesstoken.AccessToken,
		}
		if datareturnwithaccesstoken.AccessToken != "" {
			_, err = coll.InsertOne(context.TODO(), session)
			if err != nil {
				panic(err)
			}
		}
		Url = "https://api.github.com/user"
		req, err = http.NewRequest("GET", Url, nil)
		if err != nil {
			panic(err)
		}
		req.Header.Set("Authorization", "Bearer "+datareturnwithaccesstoken.AccessToken)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "PortfolioGeneratorWeb")
		Client = &http.Client{}
		resp, err := Client.Do(req)
		if err != nil {
			panic(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Println("Status:", resp.Status)
		fmt.Println("Body:", string(body))
		var gitusername Gitusername
		err = json.Unmarshal(body, &gitusername)
		if err != nil {
			panic(err)
		}
		credentials := Credentials{
			SessionId:   session.Id,
			Gitusername: gitusername.Gitusername,
		}
		json.NewEncoder(w).Encode(credentials)
	}
}

func GithubUserAdd(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		defer r.Body.Close()
		coll_user := client.Database("db").Collection("Users")
		coll_token := client.Database("db").Collection("SessionIds")
		var gituser GitUser
		err := json.NewDecoder(r.Body).Decode(&gituser)
		if err != nil {
			http.Error(w, "Invalid Json", http.StatusBadRequest)
			return
		}
		hashPassword, err := bcrypt.GenerateFromPassword([]byte(gituser.Password), bcrypt.DefaultCost)
		if err != nil {
			panic(err)
		}
		opts := options.FindOne().SetProjection(bson.D{{Key: "access_token", Value: 1}})
		var accesstoken AccessToken
		err = coll_token.FindOne(context.TODO(), bson.D{{Key: "_id", Value: gituser.Sessionid}}, opts).Decode(&accesstoken)
		if err != nil {
			panic(err)
		}
		gituser.Password = string(hashPassword)
		gituserwithaccesstoken := GitUserwithAccessToken{
			Username:    gituser.Username,
			Password:    gituser.Password,
			FullName:    gituser.FullName,
			Gitusername: gituser.Gitusername,
			Accesstoken: accesstoken.AccessToken,
		}
		_, err = coll_user.InsertOne(context.TODO(), gituserwithaccesstoken)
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
		opts = options.FindOne().SetProjection(bson.D{
			{Key: "username", Value: 1},
			{Key: "_id", Value: 1},
			{Key: "gitusername", Value: 1},
			{Key: "fullname", Value: 1},
		})
		err = coll_user.FindOne(context.TODO(), bson.D{{Key: "username", Value: gituserwithaccesstoken.Username}, {Key: "gitusername", Value: gituserwithaccesstoken.Gitusername}}, opts).Decode(&struct_return_from_db)
		if err != nil {
			panic(err)
		}
		json.NewEncoder(w).Encode(struct_return_from_db)
	}
}
