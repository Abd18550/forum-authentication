package main

import "net/http"

func fetchComments(postID int, userID int) ([]Comment, error) {
	rows, err := db.Query(`
        SELECT c.id, c.content, c.created_at, u.username,
               (SELECT COUNT(*) FROM comment_likes WHERE comment_id = c.id) AS like_count,
               EXISTS(SELECT 1 FROM comment_likes WHERE comment_id = c.id AND user_id = ?) AS user_liked
        FROM comments c
        JOIN users u ON c.user_id = u.id
        WHERE c.post_id = ?
        ORDER BY c.created_at ASC
    `, userID, postID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var comment Comment
		if err := rows.Scan(&comment.ID, &comment.Content, &comment.CreatedAt, &comment.Username, &comment.LikeCount, &comment.UserLiked); err != nil {
			return nil, err
		}
		comment.CreatedAt = convertToPalestineTime(comment.CreatedAt)
		comments = append(comments, comment)
	}

	return comments, nil
}

func createComment(w http.ResponseWriter, r *http.Request) {

	content := r.FormValue("content")
	postID := r.FormValue("post_id")

	cookie, _ := r.Cookie("session_token")

	var userID int
	db.QueryRow("SELECT id FROM users WHERE username = ?", sessions[cookie.Value]).Scan(&userID)

	db.Exec("INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)", postID, userID, content)

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/home"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)

}

func deleteComment(w http.ResponseWriter, r *http.Request) {
	commentID := r.FormValue("comment_id")
	db.Exec(`DELETE FROM comments WHERE id = ?`, commentID)
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func likeComment(w http.ResponseWriter, r *http.Request) {
	commentID := r.FormValue("comment_id")

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	var userID int
	db.QueryRow("SELECT id FROM users WHERE username = ?",sessions[cookie.Value]).Scan(&userID)

	var likeExists bool
	db.QueryRow("SELECT EXISTS(SELECT 1 FROM comment_likes WHERE user_id = ? AND comment_id = ?)", userID, commentID).Scan(&likeExists)

	if likeExists {
		db.Exec("DELETE FROM comment_likes WHERE user_id = ? AND comment_id = ?", userID, commentID)
	} else {
		db.Exec("INSERT INTO comment_likes (user_id, comment_id) VALUES (?, ?)", userID, commentID)
	}

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/home" 
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}
