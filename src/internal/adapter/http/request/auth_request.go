package request

type GetAnonymousTokenRequest struct {
	SessionId string `json:"session_id" validate:"required"`
}
