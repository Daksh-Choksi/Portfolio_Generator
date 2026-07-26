package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"google.golang.org/genai"
)

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	Gemini_Key := os.Getenv("Gemini_API")

	ClientAI, err := genai.NewClient(context.TODO(), &genai.ClientConfig{
		APIKey:  Gemini_Key,
		Backend: genai.BackendGeminiAPI,
	})

	if err != nil {
		panic(err)
	}

	fmt.Println("Connected to Gemini")

	Mongo_conn_string := os.Getenv("Mongo_URI")
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(Mongo_conn_string).SetServerAPIOptions(serverAPI)

	client, err := mongo.Connect(opts)

	if err != nil {
		panic(err)
	}

	defer client.Disconnect(context.TODO())

	err = client.Ping(context.TODO(), readpref.Primary())

	if err != nil {
		panic(err)
	}
	fmt.Println("Connected to MongoDB")

	router := mux.NewRouter()

	router.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("Hello and Welcome to the backend")) })
	router.HandleFunc("/Signup", Signup(client)).Methods("POST")
	router.HandleFunc("/Login", Signin(client)).Methods("GET", "POST")
	router.HandleFunc("/Git", Github_requests).Methods("POST")
	router.HandleFunc("/UserChoice", UserChoice(client)).Methods("POST")
	router.HandleFunc("/SaveUserChoice", SaveUserChoice(client)).Methods("POST")
	router.HandleFunc("/SaveManualUserChoice", SaveManualUserChoice(client)).Methods("POST")
	router.HandleFunc("/GitHubLogin", GitHubSignUp(client))
	router.HandleFunc("/AccessCodeExchange", AccessCodeExchangeSignUp(client))
	router.HandleFunc("/GitSignup", GithubUserAdd(client))
	router.HandleFunc("/PullAutomatedInfoBio", PullAutomatedInfoBio(client, ClientAI))
	router.HandleFunc("/PullAutomatedInfoTag", PullAutomatedInfoTag(client, ClientAI))
	router.HandleFunc("/PullAutomatedInfoShortBio", PullAutomatedInfoShortBio(client, ClientAI))
	router.HandleFunc("/PullAutomatedInfoSkills", PullAutomatedInfoSkills(client, ClientAI))
	router.HandleFunc("/AddFinalInfo", AddFinalInfo(client))
	router.HandleFunc("/upload", AddImage(client))
	router.HandleFunc("/GetUserData", GetUserData(client))

	cors_router := enableCORS(router)

	log.Fatal(http.ListenAndServe(":4000", cors_router))
}
