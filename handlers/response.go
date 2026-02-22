package handlers

import (
	"encoding/json"
	"time"
)

type Timestamp int64

func (t Timestamp) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Unix(int64(t), 0).Format(time.RFC3339))
}

type LinkResponse struct {
	ShortUrl  string `json:"short_url"`
	ShortCode string `json:"short_code"`
	Message   string `json:"message"`
}

type CodeStatResponse struct {
	LongURL    string    `json:"long_url"`
	Code       string    `json:"code"`
	ClickCount int       `json:"click_count"`
	CreatedAt  Timestamp `json:"created_at"`
}
