package observely

type Rule struct {
	ID          string
	Description string
	Match       string // simplificamos con string, luego se puede usar regex
}

type Event struct {
	RuleID     string `json:"rule_id"`
	Message    string `json:"message"`
	Stream     string `json:"stream"` // stdout o stderr
	Timestamp  int64  `json:"timestamp"`
	AppName    string `json:"app_name"`
}
