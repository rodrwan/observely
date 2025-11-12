package web

import "sync"

type Event struct {
	RuleID    string `json:"rule_id"`
	Message   string `json:"message"`
	Stream    string `json:"stream"`
	Timestamp int64  `json:"timestamp"`
	AppName   string `json:"app_name"`
}

var (
	eventStore = []Event{}
	mu         sync.Mutex
)

func storeEvent(e Event) {
	mu.Lock()
	defer mu.Unlock()

	eventStore = append(eventStore, e)
	if len(eventStore) > 1000 { // tope de memoria
		eventStore = eventStore[len(eventStore)-1000:]
	}
}

func getEvents() []Event {
	mu.Lock()
	defer mu.Unlock()

	return append([]Event(nil), eventStore...)
}
