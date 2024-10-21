package main

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"time"
)

var tpl *template.Template

func tmpl() {
	tpl = template.Must(template.ParseGlob("templates/*.html"))
}

func homePage(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	var username string
	if err == nil {
		username = sessions[cookie.Value]
	}

	var userID int
	var imgUser []byte
	db.QueryRow("SELECT id , image FROM users WHERE username = ?", username).Scan(&userID, &imgUser)

	var proImg string
	if len(imgUser) > 0 {
		proImg = base64.StdEncoding.EncodeToString(imgUser)
	} else {
		proImg = ""
	}

	rows, err := db.Query(`
    SELECT p.id, p.title, p.content, p.category, p.image, p.created_at, u.username, u.image,
           (SELECT COUNT(*) FROM post_likes WHERE post_id = p.id) AS like_count,
           EXISTS(SELECT 1 FROM post_likes WHERE post_id = p.id AND user_id = ?) AS user_liked
    FROM posts p
    JOIN users u ON p.user_id = u.id
    ORDER BY p.created_at DESC
`, userID)
	if err != nil {
		http.Error(w, "Error retrieving posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts, _ := scanPosts(rows, userID)

	data := struct {
		Username   string
		ProfileImg string
		Posts      []Post
		Categories []string
	}{
		Username:   username,
		ProfileImg: proImg,
		Posts:      posts,
		Categories: categories,
	}

	tpl.ExecuteTemplate(w, "home.html", data)
}
func scanPosts(rows *sql.Rows, userID int) ([]Post, error) {
	var posts []Post
	for rows.Next() {
		var post Post
		var imageBytes []byte
		var proImages []byte
		if err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.Category, &imageBytes,
			&post.CreatedAt, &post.Username, &proImages, &post.LikeCount, &post.UserLiked); err != nil {
			return nil, err
		}

		post.CreatedAt = convertToPalestineTime(post.CreatedAt)

		post.Image = base64.StdEncoding.EncodeToString(imageBytes)
		if len(proImages) > 0 {
			post.ProfileImage = base64.StdEncoding.EncodeToString(proImages)
		} else {
			post.ProfileImage = ""
		}
		comments, _ := fetchComments(post.ID, userID)
		post.Comments = comments

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}
func convertToPalestineTime(t time.Time) time.Time {
	location, err := time.LoadLocation("Asia/Jerusalem")
	if err != nil {
		fmt.Println("Error loading location:", err)
		return t
	}

	palestineTime := t.In(location)

	return palestineTime
}
