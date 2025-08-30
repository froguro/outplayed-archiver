package models

import "time"

type Clip struct {
    ID          string    `json:"id"`
    OriginalURL string    `json:"original_url"`
    LocalPath   string    `json:"local_path"`
    UserID      string    `json:"user_id"`
    Username    string    `json:"username"`
    ChannelID   string    `json:"channel_id"`
    MessageID   string    `json:"message_id"`
    CreatedAt   time.Time `json:"created_at"`
    FileSize    int64     `json:"file_size"`
    GameName    string    `json:"game_name,omitempty"`
}

