package main

import (
	"fmt"
	"go_auth_project/handlers/hello"
	"net/http"
)

func main() {
	// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	// 	fmt.Fprintln(w, "Hello Manikanta!")
	// })
	http.HandleFunc("/hello", hello.Hello)
	fmt.Println("Server running at http://localhost:4000")
	http.ListenAndServe(":4000", nil)
}
