package video

import "errors"

// 视频模块领域错误。
var (
	ErrVideoNotFound = errors.New("video not found")
	ErrEmptyTitle    = errors.New("title is required")
	ErrEmptyPlayURL  = errors.New("play url is required")
	ErrEmptyCoverURL = errors.New("cover url is required")
	ErrInvalidVideo  = errors.New("video is nil")
	ErrNotOwner      = errors.New("not the video owner")
)
