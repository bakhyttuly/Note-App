package models

type Note struct {
	ID         uint     `json:"id"`
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	CategoryID uint     `json:"category_id"`
	Category   Category `json:"category"`
}

type Category struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type SearchResult struct {
	Query   string `json:"query"`
	Total   int    `json:"total"`
	Results []Note `json:"results"`
}
