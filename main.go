package main

import (
	"log"
	"net/http"
)

func setupRoutes() {

	manager := newManager()

	http.Handle("/", http.FileServer(http.Dir("./login")))
	http.Handle("/chat/", http.StripPrefix("/chat/", http.FileServer(http.Dir("chat"))))
	http.HandleFunc("/chat/ws", manager.serveWS)
}

func main() {
	setupRoutes()

	log.Println("Server Lauched at port: 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server unable to launch: ", err)
	}
}
