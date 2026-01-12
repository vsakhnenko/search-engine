package models

type Document struct {
	Type    string   `json:"type"`
	Name    string   `json:"Name"`
	Url     string   `json:"Url"`
	Content string   `json:"Content"`
	Tags    []string `json:"Tags"`
}
