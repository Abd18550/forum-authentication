package main

import (
	"encoding/base64"
	"net/http"
)

func getUserInfo(username string) (int, string) {
	var userID int
	var imgUser []byte

	db.QueryRow("SELECT id, image FROM users WHERE username = ?", username).Scan(&userID, &imgUser)

	var proImg string
	if len(imgUser) > 0 {
		proImg = base64.StdEncoding.EncodeToString(imgUser)
	} else {
		proImg = ""
	}

	return userID, proImg
}

func FilterCategories(w http.ResponseWriter, r *http.Request) {
	selectedCategory := r.URL.Query().Get("category")
	cookie, err := r.Cookie("session_token")
	var username string
	if err == nil {
		username = sessions[cookie.Value]
	}

	userID, proImg := getUserInfo(username)

	rows, _ := db.Query(`
	 SELECT p.id, p.title, p.content, p.category, p.image, p.created_at, u.username, u.image,
           (SELECT COUNT(*) FROM post_likes WHERE post_id = p.id) AS like_count,
           EXISTS(SELECT 1 FROM post_likes WHERE post_id = p.id AND user_id = ?) AS user_liked
	FROM posts p 
	JOIN users u ON p.user_id = u.id
	WHERE p.category = ?
	ORDER BY p.created_at DESC
`, userID, selectedCategory)

	defer rows.Close()

	posts, _ := scanPosts(rows, userID)

	data.Username = username
	data.Posts = posts
	data.ProfileImg = proImg
	data.Categories = categories
	data.SelectedCategory = selectedCategory

	tpl.ExecuteTemplate(w, "categories.html", data)
}

func myPosts(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	username := sessions[cookie.Value]

	userID, proImg := getUserInfo(username)

	rows, _ := db.Query(`
		SELECT p.id, p.title, p.content, p.category, p.image, p.created_at, u.username, u.image,
			(SELECT COUNT(*) FROM post_likes WHERE post_id = p.id) AS like_count,
			EXISTS(SELECT 1 FROM post_likes WHERE post_id = p.id AND user_id = ?) AS user_liked
		FROM posts p 
		JOIN users u ON p.user_id = u.id
		WHERE u.username = ?
		ORDER BY p.created_at DESC
	`, userID, username)

	defer rows.Close()

	posts, _ := scanPosts(rows, userID)

	data.Username = username
	data.ProfileImg = proImg
	data.Posts = posts
	data.Categories = categories

	tpl.ExecuteTemplate(w, "myposts.html", data)
}

func likedPosts(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	username := sessions[cookie.Value]

	userID, proImg := getUserInfo(username)
	rows, _ := db.Query(`
     SELECT p.id, p.title, p.content, p.category, p.image, p.created_at, u.username, u.image,
               (SELECT COUNT(*) FROM post_likes WHERE post_id = p.id) AS like_count,
               1 AS user_liked
        FROM posts p
        JOIN users u ON p.user_id = u.id
        JOIN post_likes pl ON p.id = pl.post_id
        WHERE pl.user_id = ?
        ORDER BY p.created_at DESC
    `, userID)

	defer rows.Close()

	posts, _ := scanPosts(rows, userID)

	data.Username = username
	data.ProfileImg = proImg
	data.Posts = posts
	data.Categories = categories

	tpl.ExecuteTemplate(w, "mylikedposts.html", data)
}
