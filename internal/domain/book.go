package domain

type Book struct {
	ID     int     `json:"id"`
	Title  string  `json:"title"`
	Author *string `json:"author,omitempty"`
	Year   int     `json:"year"`
	Status string  `json:"status"`
}
