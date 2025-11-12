package web

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/rodrwan/observely/web/templates"
)

func ReceiveEventHandler(w http.ResponseWriter, r *http.Request) {
	var e Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		log.Println("invalid event", err)
		http.Error(w, "invalid event", http.StatusBadRequest)
		return
	}

	storeEvent(e)
	broadcastEvent(e)

	w.WriteHeader(http.StatusAccepted)
}

func EventsPageHandler(w http.ResponseWriter, r *http.Request) {
	component := templates.Layout()
	component.Render(r.Context(), w)
}
