package main

import (
	"fmt"
	"net/http"
)

func main() {
	createDB()
	tmpl()

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/register", registerPage)
	http.HandleFunc("/login", loginPage)
	http.HandleFunc("/home", homePage)
	http.HandleFunc("/logout", logout)
	http.HandleFunc("/create-post", createPost)
	http.HandleFunc("/delete-post", deletePost)
	http.HandleFunc("/create-comment", createComment)
	http.HandleFunc("/delete-comment", deleteComment)
	http.HandleFunc("/toggle-like-post", likePost)
	http.HandleFunc("/toggle-like-comment", likeComment)
	http.HandleFunc("/Categories", FilterCategories)
	http.HandleFunc("/MyPosts", myPosts)
	http.HandleFunc("/MyLikedPosts", likedPosts)
	http.HandleFunc("/auth/google", googleLogin)
    http.HandleFunc("/auth/google/callback", googleCallback)
	
	http.HandleFunc("/auth/github", githubLogin)
    http.HandleFunc("/auth/github/callback", githubCallback)
	http.HandleFunc("/", homePage)

	fmt.Println("Server is running on http://localhost:3000")
    http.ListenAndServe(":3000", nil)
	// fmt.Println("Server is running on https://localhost:443")
	// tlsSecurity()
}
