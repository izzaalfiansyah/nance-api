package api

type SuccessResponse[T any] struct {
	Message string `json:"message"`
	Data    *T     `json:"data"`
}

type FailResponse struct {
	Message string   `json:"message"`
	Errors  []string `json:"errors"`
}

func Success(message string, data ...any) *SuccessResponse[any] {
	var d any

	if len(data) > 0 {
		d = data[0]
	}

	return &SuccessResponse[any]{
		Message: message,
		Data:    &d,
	}
}

func Fail(message string, errors ...string) *FailResponse {
	return &FailResponse{
		Message: message,
		Errors:  errors,
	}
}
