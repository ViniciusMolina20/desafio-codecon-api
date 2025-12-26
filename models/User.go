package models

type User struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	Age     int        `json:"age"`
	Score   int        `json:"score"`
	Active  bool       `json:"active"`
	Country string     `json:"country"`
	Team    UserTeam   `json:"team"`
	Logs    []UserLogs `json:"logs"`
}

type UserTeam struct {
	Name     string        `json:"name"`
	Leader   bool          `json:"leader"`
	Projects []UserProject `json:"projects"`
}

type UserProject struct {
	Name      string `json:"name"`
	Completed bool   `json:"completed"`
}

type UserLogs struct {
	Date   string     `json:"date"`
	Action TipoAction `json:"action"`
}

type SuperUser struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	Age     int        `json:"age"`
	Score   int        `json:"score"`
	Active  bool       `json:"active"`
	Country string     `json:"country"`
	Team    UserTeam   `json:"team"`
	Logs    []UserLogs `json:"logs"`
}
