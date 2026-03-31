package models

type Supplier struct {
	ID      string `json:"id"`
	Company string `json:"company"`
	Rating  int    `json:"rating"`
}
