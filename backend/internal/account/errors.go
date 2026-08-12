package account

import "errors"

// 账号模块领域错误。
// Service 层返回这些语义错误，Handler 层通过 errors.Is() 做 HTTP 状态码映射。
var (
	ErrUsernameTaken      = errors.New("username already exists")
	ErrNewUsernameRequired = errors.New("new_username is required")
	ErrInvalidCredentials  = errors.New("invalid username or password")
	ErrAccountNotFound     = errors.New("account not found")
	ErrTokenRequired       = errors.New("token is required")
	ErrTokenRevoked        = errors.New("token has been revoked")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrEmptyPassword       = errors.New("password cannot be empty")
)
