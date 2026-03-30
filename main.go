package main

import (
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

func main() {
	InitConfig()

	if err := InitDB(); err != nil {
		log.Fatal("Failed to initialize database: ", err)
	}

	InitRedis()
	http.HandleFunc("/ws", HandleConnections)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "chat.html")
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("ListenAndServe Error: ", err)
	}
}
