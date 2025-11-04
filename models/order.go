package models

type Order struct {
    ID        int     `json:"id"`
    UserID    string   `json:"user_id"`
    Total     float64 `json:"total"`
    Status    string  `json:"status"`
}