package schema

type Config struct {
	Type       string   `json:"type"`
	Path       string   `json:"path"`
	Successors []string `json:"successors"`
	Scatter    string   `json:"scatter"`
}

type Task struct {
	Id     string `json:"id"`
	Config Config `json:"config"`
}

type Schema struct {
	Id    string `json:"id"`
	Tasks []Task `json:"tasks"`
}
