package request

type ListBooksRequest struct {
	Q     string `form:"q" binding:"omitempty,max=200"`
	Page  int    `form:"page" binding:"omitempty,min=1"`
	Limit int    `form:"limit" binding:"omitempty,min=1,max=100"`
}
