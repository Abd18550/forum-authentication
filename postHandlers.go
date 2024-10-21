package main

import (
	"fmt"
	"io"
	"net/http"
)

func createPost(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	content := r.FormValue("content")
	category := r.FormValue("category")
	cookie, _ := r.Cookie("session_token")

	var imageBytes []byte

	file, fileHeader, err := r.FormFile("image")
	if err == nil {
		if fileHeader.Size > 20*1024*1024 { 
            http.Error(w, "File size exceeds the limit of 20 MB", http.StatusBadRequest)
            return
        }
		defer file.Close()
		imageBytes, err = io.ReadAll(file)
		if err != nil {
			http.Error(w, "Error reading file", http.StatusInternalServerError)
			return
		}
	}

	var userID int
	db.QueryRow("SELECT id FROM users WHERE username = ?", sessions[cookie.Value]).Scan(&userID)
	fmt.Println(sessions[cookie.Value])
	db.Exec("INSERT INTO posts (user_id, title, content, category, image) VALUES (?, ?, ?, ?, ?)", userID, title, content, category, imageBytes)

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func deletePost(w http.ResponseWriter, r *http.Request) {
	postID := r.FormValue("post_id")
	db.Exec(`DELETE FROM posts WHERE id = ? `, postID)
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func likePost(w http.ResponseWriter, r *http.Request) {
	postID := r.FormValue("post_id")

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	var userID int
	db.QueryRow("SELECT id FROM users WHERE username = ?", sessions[cookie.Value]).Scan(&userID)

	var likeExists bool
	db.QueryRow("SELECT EXISTS(SELECT 1 FROM post_likes WHERE user_id = ? AND post_id = ?)", userID, postID).Scan(&likeExists)

	if likeExists {
		db.Exec("DELETE FROM post_likes WHERE user_id = ? AND post_id = ?", userID, postID)
	} else {
		db.Exec("INSERT INTO post_likes (user_id, post_id) VALUES (?, ?)", userID, postID)
	}

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/home"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}
