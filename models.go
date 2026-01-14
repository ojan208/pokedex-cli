package main

type Area struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type MapAreas struct {
	Count   int    `json:"count"`
	Next    string `json:"next"`
	Prev    string `json:"previous"`
	Results []Area `json:"results"`
}

type pokemonArea struct {
	Id     int    `json:"id"`
	Name   string `json:"name"`
	Result []struct {
		Pokemon struct {
			Name string `json:"name"`
			Url  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	Id      int    `json:"id"`
	Name    string `json:"name"`
	Weight  int    `json:"weight"`
	Height  int    `json:"height"`
	BaseExp int    `json:"base_experience"`
	Stat    []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `"json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}
