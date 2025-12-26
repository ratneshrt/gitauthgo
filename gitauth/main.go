package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("No .env file found")
	}
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			return
		}

		next.ServeHTTP(w, r)
	})
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `<a href="/auth/github">LOGIN</a>`)
}

func getGithubClientId() string {
	githubClientID, exists := os.LookupEnv("CLIENT_ID")
	if !exists {
		log.Fatal("Github Client ID not defined in the .env")
	}
	return githubClientID
}

func getGithubClientSec() string {
	githubClientSec, exists := os.LookupEnv("CLIENT_ID_SEC")
	if !exists {
		log.Fatal("Github Client Sec not defined in .env")
	}
	return githubClientSec
}

func githubLoginHandler(w http.ResponseWriter, r *http.Request) {
	githubClientId := getGithubClientId()
	redirectURL := fmt.Sprintf(
		"https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s",
		githubClientId,
		"http://localhost:3000/auth/github/callback",
	)

	http.Redirect(w, r, redirectURL, 301)
}

func getGithubAccessToken(code string) string {
	clientId := getGithubClientId()
	clientSec := getGithubClientSec()

	requestBodyMap := map[string]string{
		"client_id":     clientId,
		"client_secret": clientSec,
		"code":          code,
	}

	requestJSON, _ := json.Marshal(requestBodyMap)

	req, reqerr := http.NewRequest(
		"POST",
		"https://github.com/login/oauth/access_token",
		bytes.NewBuffer(requestJSON),
	)

	if reqerr != nil {
		log.Panic("Request creation failed")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, resperr := http.DefaultClient.Do(req)
	if resperr != nil {
		log.Panic("Request Failed")
	}

	respbody, _ := io.ReadAll(resp.Body)

	type githubAccessTokenResponse struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		Scope       string `json:"scope"`
	}

	var ghresp githubAccessTokenResponse
	json.Unmarshal(respbody, &ghresp)
	return ghresp.AccessToken
}

func githubCallbackHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")

	githubAccessToken := getGithubAccessToken(code)

	githubData := getGitHubData(githubAccessToken)

	http.Redirect(w, r, "http://localhost:5173/dashboard?user="+url.QueryEscape(githubData), http.StatusFound)
}

func getGitHubData(acessToken string) string {
	req, reqerr := http.NewRequest(
		"GET",
		"https://api.github.com/user",
		nil,
	)
	if reqerr != nil {
		log.Panic("API req creation failed")
	}
	authorizationHeaderValue := fmt.Sprintf("token %s", acessToken)
	req.Header.Set("Authorization", authorizationHeaderValue)

	resp, resperr := http.DefaultClient.Do(req)
	if resperr != nil {
		log.Panic("Request failed")
	}

	respbody, _ := io.ReadAll(resp.Body)

	return string(respbody)

}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/auth/github/", githubLoginHandler)
	mux.HandleFunc("/auth/github/callback", githubCallbackHandler)

	fmt.Println("[ UP ON PORT 3000 ]")
	log.Panic(
		http.ListenAndServe(":3000", enableCORS(mux)),
	)
}
