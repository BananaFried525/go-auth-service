package entity

type Auth struct {
	Id          string `json:"id"`
	AccessToken string `json:"access_token"`
}

type Permission struct {
	Scope  string `json:"scope"`
	Action string `json:"action"`
}

type RolePermission struct {
	Name       string       `json:"name"`
	Permission []Permission `json:"permission"`
}
