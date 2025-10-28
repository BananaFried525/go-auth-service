package model

type Permission struct {
	ID        int    `json:"id"`
	Scope     string `json:"scope"`
	Action    string `json:"action"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
