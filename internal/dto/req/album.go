package req

// GetAlbumsRequest represents the request parameters for getting albums
type GetAlbumsRequest struct {
	Page  int `form:"page" binding:"omitempty,min=1"`
	Limit int `form:"limit" binding:"omitempty,min=1,max=100"`
}