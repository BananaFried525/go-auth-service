package entity

type Auth struct {
	Id          string `json:"id"`
	AccessToken string `json:"access_token"`
	Data        interface{}
}
