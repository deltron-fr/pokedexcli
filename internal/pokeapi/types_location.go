package pokeapi

type Location struct {
	Area     []Result `json:"results"`
	Next     string   `json:"next"`
	Previous string   `json:"previous"`
}

type Result struct {
	Name string `json:"name"`
}
