package imdb

// Title is the primary record emitted by top, toptv, popular, and search.
type Title struct {
	Rank        int    `json:"rank"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Year        string `json:"year"`
	Rating      string `json:"rating"`
	Votes       string `json:"votes"`
	Genre       string `json:"genre"`
	Type        string `json:"type"`
	Description string `json:"description"`
	URL         string `json:"url"`
}

// TitleDetail carries the richer fields available on a single title page.
type TitleDetail struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Year        string   `json:"year"`
	Rating      string   `json:"rating"`
	Votes       string   `json:"votes"`
	Genre       string   `json:"genre"`
	Description string   `json:"description"`
	Directors   []string `json:"directors"`
	Actors      []string `json:"actors"`
	Keywords    []string `json:"keywords"`
	Duration    string   `json:"duration"`
	Language    string   `json:"language"`
	Country     string   `json:"country"`
	URL         string   `json:"url"`
}
