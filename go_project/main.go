package main

import (
    "fmt"
    "net/http"
)

func main() {
    http.HandleFunc("/", homePage)
    http.HandleFunc("/about", aboutPage)
    http.ListenAndServe(":8080", nil)
}

func homePage(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Добро пожаловать!")
}
// ... остальные обработчики