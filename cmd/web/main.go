package main

import (
	"log"
	"net/http"

	"github.com/rodrwan/observely/web"
)

func main() {
	log.Println("Observely Server corriendo en http://localhost:8081")

	http.HandleFunc("/", web.EventsPageHandler)
	http.HandleFunc("/events", web.ReceiveEventHandler)
	http.HandleFunc("/ws", web.WsHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	log.Fatal(http.ListenAndServe(":8081", nil))
}
