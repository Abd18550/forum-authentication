package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
)

var (
	googleOauthConfig = oauth2.Config{
		RedirectURL:  "http://localhost:3000/auth/google/callback",
		ClientID:     "1091640840866-1b319f8u1liqi9mnugu2hgt7atvfrtrj.apps.googleusercontent.com",
		ClientSecret: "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",
		Scopes:       []string{"email", "profile"},
		Endpoint:     google.Endpoint,
	}
	githubOauthConfig = oauth2.Config{
		RedirectURL:  "http://localhost:3000/auth/github/callback",
		ClientID:     "Ov23liSsb1LOCRRSklX4",
		ClientSecret: "45f80d448ae3a18728e47f665c7f2d3b83076668",
		Scopes:       []string{"email", "profile"},
		Endpoint:     github.Endpoint,
	}
	oauthStateString = "random" // Random string to protect against CSRF
)

var sessions = make(map[string]string)

func buildSession(w http.ResponseWriter, username string) {
	sessionToken := uuid.New().String()

	for token, user := range sessions {
		if user == username {
			delete(sessions, token)
			break
		}
	}

	sessions[sessionToken] = username

	http.SetCookie(w, &http.Cookie{
		Name:    "session_token",
		Value:   sessionToken,
		Path:    "/",
		Expires: time.Now().Add(1 * time.Hour).UTC(),
	})
}

func registerPage(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil && sessions[cookie.Value] != "" {
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	if r.Method == "POST" {
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Error hashing password", http.StatusInternalServerError)
			return
		}
		var imageBytes []byte

		file, _, err := r.FormFile("image")
		if err == nil {
			defer file.Close()
			imageBytes, err = io.ReadAll(file)
			if err != nil {
				http.Error(w, "Error reading file", http.StatusInternalServerError)
				return
			}
		}
		_, err = db.Exec("INSERT INTO users (username, email, password, image) VALUES (?, ?, ?, ?)", username, email, hashedPassword, imageBytes)
		if err != nil {
			msg := "Username or Email already exists"
			tpl.ExecuteTemplate(w, "register.html", msg)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	tpl.ExecuteTemplate(w, "register.html", nil)
}

func loginPage(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil && sessions[cookie.Value] != "" {
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodPost {
		// time.Sleep(11 * time.Second)

		username := r.FormValue("username")
		password := r.FormValue("password")

		var hashedPassword string
		err := db.QueryRow("SELECT password FROM users WHERE username = ?", username).Scan(&hashedPassword)
		if err != nil || bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)) != nil {
			msg := "Invalid username or password"
			tpl.ExecuteTemplate(w, "login.html", msg)
			return
		}

		buildSession(w, username)

		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	tpl.ExecuteTemplate(w, "login.html", nil)
}

func logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   "session_token",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func googleLogin(w http.ResponseWriter, r *http.Request) {
	url := googleOauthConfig.AuthCodeURL(oauthStateString)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func githubLogin(w http.ResponseWriter, r *http.Request) {
	url := githubOauthConfig.AuthCodeURL(oauthStateString)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func googleCallback(w http.ResponseWriter, r *http.Request) {
	if r.FormValue("state") != oauthStateString {
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	code := r.FormValue("code")
	token, err := googleOauthConfig.Exchange(oauth2.NoContext, code)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	client := googleOauthConfig.Client(oauth2.NoContext, token)
	response, err := client.Get("https://www.googleapis.com/oauth2/v1/userinfo?alt=json")
	if err != nil {
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}
	defer response.Body.Close()

	var user struct {
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}

	if err := json.NewDecoder(response.Body).Decode(&user); err != nil {
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	imageResponse, err := http.Get(user.Picture)
	if err != nil {
		log.Println("Error fetching profile image:", err)
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}
	defer imageResponse.Body.Close()

	imageBytes, err := io.ReadAll(imageResponse.Body)
	if err != nil {
		log.Println("Error reading profile image:", err)
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	_, err = db.Exec(`
    INSERT INTO users (username, email, provider, image)
    VALUES (?, ?, 'google', ?)
    ON CONFLICT(email) DO UPDATE SET username = ?, image = ?`,
		user.Name, user.Email, imageBytes, user.Name, imageBytes)

	if err != nil {
		log.Println("Error inserting or updating user:", err)
	}

	buildSession(w, user.Name)

	http.Redirect(w, r, "/home", http.StatusSeeOther)

}

func githubCallback(w http.ResponseWriter, r *http.Request) {
	if r.FormValue("state") != oauthStateString {
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	code := r.FormValue("code")
	token, err := githubOauthConfig.Exchange(oauth2.NoContext, code)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	client := githubOauthConfig.Client(oauth2.NoContext, token)
	response, err := client.Get("https://api.github.com/user")
	if err != nil {
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}
	defer response.Body.Close()

	var user struct {
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"avatar_url"`
	}

	if err := json.NewDecoder(response.Body).Decode(&user); err != nil {
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	imageResponse, err := http.Get(user.Picture)
	if err != nil {
		log.Println("Error fetching profile image:", err)
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}
	defer imageResponse.Body.Close()

	imageBytes, err := io.ReadAll(imageResponse.Body)
	if err != nil {
		log.Println("Error reading profile image:", err)
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	_, err = db.Exec(`
    INSERT INTO users (username, email, provider, image)
    VALUES (?, ?, 'github', ?)
    ON CONFLICT(email) DO UPDATE SET username = ?, image = ?`,
		user.Name, user.Email, imageBytes, user.Name, imageBytes)

	if err != nil {
		log.Println("Error inserting or updating user:", err)
	}

	buildSession(w, user.Name)

	http.Redirect(w, r, "/home", http.StatusSeeOther)

}
