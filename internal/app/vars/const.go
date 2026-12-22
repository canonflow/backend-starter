package vars

import "errors"

const (
	JWTUserIDKey = "__jwt_user_id_key__"
	JWTEmailKey  = "__jwt_email_key__"
)

var ErrSessionNotFound = errors.New("Session not found or expired")
