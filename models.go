package main

import "time"

type Post struct {
	ID           int
	Title        string
	Content      string
	Category     string
	Image        string
	CreatedAt    time.Time
	Username     string
	ProfileImage string
	Comments     []Comment
	LikeCount    int
	UserLiked    bool
}

type Comment struct {
	ID        int
	PostID    int
	Username  string
	Content   string
	CreatedAt time.Time
	LikeCount int
	UserLiked bool
}

var data struct {
	Username         string
	ProfileImg       string
	Posts            []Post
	Categories       []string
	SelectedCategory string
}

var categories = []string{
	"General Discussion",
	"News and Updates",
	"Technology",
	"Software Development",
	"Hardware and Gadgets",
	"AI and Machine Learning",
	"Cybersecurity",
	"Internet of Things (IoT)",
	"Programming Languages",
}
