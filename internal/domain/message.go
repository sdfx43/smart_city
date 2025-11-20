package domain

type Message struct {
	Content string `json:"content"`
}

type GeoRequest struct {
	Message string `json:"message" binding:"required"`
}

type GeoResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    string `json:"data"`
}
