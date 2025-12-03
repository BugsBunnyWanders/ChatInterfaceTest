package models

type User struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	CreatedAt string `json:"created_at"`
}

type Room struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

type Message struct {
	ID         string  `json:"id"`
	SenderID   string  `json:"sender_id"`
	RoomID     string  `json:"room_id"`
	Content    string  `json:"content"`
	CreatedAt  *string `json:"created_at"`
	UserJoined *string `json:"user_joined"`
}
