package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserInfo struct {
	Username       string                 `bson:"username"`
	Password       string                 `bson:"password"`
	FullName       string                 `bson:"fullname"`
	GitHubusername string                 `bson:"gitusername"`
	Repos          []GitRepoWithTechStack `bson:"repos"`
	Education      []EducationStruct      `bson:"education"`
	Email          string                 `bson:"email"`
	GitHub         string                 `bson:"github"`
	Linkedin       string                 `bson:"linkedin"`
	Longbio        string                 `bson:"longbio"`
	Shortbio       string                 `bson:"shortbio"`
	Skills         string                 `bson:"skills"`
	Tagline        string                 `bson:"tagline"`
	ProfilePic     string                 `bson:"ProfilePic"`
}

type ManualUserInfo struct {
	Username       string            `bson:"username"`
	Password       string            `bson:"password"`
	FullName       string            `bson:"fullname"`
	GitHubusername string            `bson:"gitusername"`
	Repos          []Manualrepo      `bson:"repos"`
	Education      []EducationStruct `bson:"education"`
	Email          string            `bson:"email"`
	GitHub         string            `bson:"github"`
	Linkedin       string            `bson:"linkedin"`
	Longbio        string            `bson:"longbio"`
	Shortbio       string            `bson:"shortbio"`
	Skills         string            `bson:"skills"`
	Tagline        string            `bson:"tagline"`
	ProfilePic     string            `bson:"ProfilePic"`
}

func runcommand(dir string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir

	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("%v: %v", err, stderr.String())
	}
	return nil
}

func zipFolder(source, target string) error {
	zipfile, err := os.Create(target)
	if err != nil {
		return err
	}
	defer zipfile.Close()

	archive := zip.NewWriter(zipfile)
	defer archive.Close()

	filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		Fileheader, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}

		relpath, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}

		Fileheader.Name = filepath.ToSlash(relpath)

		if info.IsDir() {
			Fileheader.Name += "/"
		} else {
			Fileheader.Method = zip.Deflate
		}

		writer, err := archive.CreateHeader(Fileheader)
		if err != nil {
			return err
		}

		if !info.IsDir() {
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()
			_, err = io.Copy(writer, file)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

func GetUserData(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		mongo_id, err := bson.ObjectIDFromHex(r.URL.Query().Get("mongo_id"))
		if err != nil {
			http.Error(w, "Could not convert mongo_id", 500)
			return
		}
		manual := r.URL.Query().Get("manual")
		coll := client.Database("db").Collection("Users")
		var userinfo interface{}
		if manual == "true" {
			userinfo = ManualUserInfo{}
		} else {
			userinfo = UserInfo{}
		}
		err = coll.FindOne(context.TODO(), bson.D{{Key: "_id", Value: mongo_id}}, options.FindOne().SetProjection(bson.D{{Key: "accesstoken", Value: 0}})).Decode(&userinfo)
		if err != nil {
			http.Error(w, "Problem Finding User", 500)
			return
		}
		file, err := os.Create("../Frontend/Portfolio-Frontend/src/UserPortfolio/src/UserData.json")
		if err != nil {
			http.Error(w, "Problem Creating the UserData file", 500)
			return
		}
		defer file.Close()
		Bytes, err := json.Marshal(userinfo)
		if err != nil {
			http.Error(w, "Could not get bytes", 500)
			return
		}
		_, err = file.Write(Bytes)
		if err != nil {
			http.Error(w, "Could not write UserData.json", 500)
			return
		}

		projectDir := "../Frontend/Portfolio-Frontend/src/UserPortfolio"

		err = runcommand(projectDir, "npm", "install")
		if err != nil {
			http.Error(w, "npm install failed: "+err.Error(), 500)
			return
		}

		err = runcommand(projectDir, "npm", "run", "build")
		if err != nil {
			http.Error(w, "npm run build failed", 500)
			return
		}

		zipPath := "../Frontend/Portfolio-Frontend/src/UserPortfolio/portfolio.zip"
		err = zipFolder(filepath.Join(projectDir, "dist"), zipPath)
		if err != nil {
			http.Error(w, "The zip folder could not be created", 500)
			return
		}
		w.Header().Set("Content-Disposition", "attachment; filename=portfolio.zip")

		http.ServeFile(w, r, zipPath)
	}
	// Now we have all the data in userData.json as well, we just have to make all the files for the zip file now.
}
