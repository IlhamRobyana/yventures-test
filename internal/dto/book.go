package dto

type BookResponse struct {
	ISBN13        string                `json:"isbn13"`
	Title         string                `json:"title"`
	Subtitle      *string               `json:"subtitle"`
	Contributors  []ContributorResponse `json:"contributors"`
	Publisher     string                `json:"publisher"`
	PublishedDate string                `json:"published_date"`
	Language      string                `json:"language"`
	PageCount     int                   `json:"page_count"`
	Subjects      []string              `json:"subjects"`
	Prices        []PriceResponse       `json:"prices"`
}

type ContributorResponse struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

type PriceResponse struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Type     string  `json:"type"`
}
