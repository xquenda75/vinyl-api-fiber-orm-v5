package model

type User struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

type TokenResponse struct {
	Token   string `json:"token"`
	Expires int64  `json:"expires"`
}
