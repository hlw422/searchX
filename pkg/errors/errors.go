package errors

import (
	"fmt"
	"net/http"
)

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

func Wrap(err error, code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Common errors
var (
	ErrNotFound       = New(http.StatusNotFound, "resource not found")
	ErrBadRequest     = New(http.StatusBadRequest, "bad request")
	ErrUnauthorized   = New(http.StatusUnauthorized, "unauthorized")
	ErrForbidden      = New(http.StatusForbidden, "forbidden")
	ErrConflict       = New(http.StatusConflict, "resource already exists")
	ErrInternal       = New(http.StatusInternalServerError, "internal server error")
	ErrTooManyRequests = New(http.StatusTooManyRequests, "too many requests")
	ErrTimeout        = New(http.StatusGatewayTimeout, "request timeout")
)

// Helper functions for creating common errors
func NewNotFoundError(message string) *AppError {
	return New(http.StatusNotFound, message)
}

func NewBadRequestError(message string) *AppError {
	return New(http.StatusBadRequest, message)
}

func NewUnauthorizedError(message string) *AppError {
	return New(http.StatusUnauthorized, message)
}

func NewForbiddenError(message string) *AppError {
	return New(http.StatusForbidden, message)
}

func NewConflictError(message string) *AppError {
	return New(http.StatusConflict, message)
}

func NewInternalServerError(message string) *AppError {
	return New(http.StatusInternalServerError, message)
}

func NewTooManyRequestsError(message string) *AppError {
	return New(http.StatusTooManyRequests, message)
}

// Domain errors
var (
	ErrUserNotFound      = New(10001, "user not found")
	ErrUserAlreadyExists = New(10002, "user already exists")
	ErrInvalidPassword   = New(10003, "invalid password")
	ErrUserDisabled      = New(10004, "user is disabled")

	ErrContentNotFound      = New(20001, "content not found")
	ErrContentAlreadyExists = New(20002, "content already exists")
	ErrContentNotPublished  = New(20003, "content not published")

	ErrCategoryNotFound      = New(30001, "category not found")
	ErrCategoryAlreadyExists = New(30002, "category already exists")
	ErrCategoryHasChildren   = New(30003, "category has children")

	ErrTagNotFound      = New(40001, "tag not found")
	ErrTagAlreadyExists = New(40002, "tag already exists")

	ErrSearchFailed    = New(50001, "search failed")
	ErrIndexFailed     = New(50002, "index failed")
	ErrQueryParseError = New(50003, "query parse error")

	ErrDocumentNotFound  = New(60001, "document not found")
	ErrDocumentParseFail = New(60002, "document parse failed")

	ErrCrawlTaskNotFound = New(70001, "crawl task not found")
	ErrCrawlTaskRunning  = New(70002, "crawl task is already running")

	ErrRecommendFailed = New(80001, "recommendation failed")
	ErrVectorSearchFailed = New(90001, "vector search failed")
)