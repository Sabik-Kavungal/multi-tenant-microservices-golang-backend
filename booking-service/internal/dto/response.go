package dto

// ApiResponse is the standard API response envelope (matches catalog-service).
type ApiResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Error   *string     `json:"error"`
}

func Success(data interface{}) ApiResponse {
	return ApiResponse{Success: true, Data: data, Error: nil}
}

func Fail(msg string) ApiResponse {
	return ApiResponse{Success: false, Data: nil, Error: &msg}
}
