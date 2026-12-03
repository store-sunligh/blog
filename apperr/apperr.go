package apperr

import (
	"fmt"
	"net/http"
)

// AppError 统一应用错误结构
type AppError struct {
	Status  int    // HTTP 状态码
	Message string // 返回给前端的提示信息
	Err     error  // 内部真实错误（仅用于日志记录，不暴露给前端）
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Status, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Status, e.Message)
}

// New 创建新错误
func New(status int, message string, err error) *AppError {
	return &AppError{Status: status, Message: message, Err: err}
}

// WithErr 附加内部错误（用于数据库错误等需要记录堆栈的场景）
func (e *AppError) WithErr(err error) *AppError {
	return &AppError{Status: e.Status, Message: e.Message, Err: err}
}

// 预定义全局标准错误
var (
	ErrInvalidParams   = New(http.StatusBadRequest, "请求参数错误", nil)
	ErrUnauthorized    = New(http.StatusUnauthorized, "未授权或登录已过期", nil)
	ErrForbidden       = New(http.StatusForbidden, "无权执行此操作", nil)
	ErrPostNotFound    = New(http.StatusNotFound, "文章不存在", nil)
	ErrCommentNotFound = New(http.StatusNotFound, "评论不存在", nil)
	ErrDatabase        = New(http.StatusInternalServerError, "数据库操作失败", nil)
	ErrInternal        = New(http.StatusInternalServerError, "服务器内部错误", nil)
)
