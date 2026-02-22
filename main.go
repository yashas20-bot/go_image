package main

import (
	"fmt"
	"io"
	"net/http"
)

// Home route
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is running 🚀"))
}

// Image API
func imageHandler(w http.ResponseWriter, r *http.Request) {
	imageURL := "https://picsum.photos/400"

	resp, err := http.Get(imageURL)
	if err != nil {
		http.Error(w, "Failed to fetch image", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "image/jpeg")
	io.Copy(w, resp.Body)
}

func main() {
	// 🔥 IMPORTANT: Specific route first
	http.HandleFunc("/image", imageHandler)

	// 🔥 Root route last
	http.HandleFunc("/", homeHandler)

	fmt.Println("Server running on port 8080")
	http.ListenAndServe(":8080", nil)
}
