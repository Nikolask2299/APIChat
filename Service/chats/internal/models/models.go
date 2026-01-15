package models

import "time"

// Chat model 
// @Description Chat model
type Chat struct {
	ID         int `gorm:"primaryKey"`
	Title      string `gorm:"not null"`
	CreatedAt time.Time
	Messages   []Message `gorm:"foreignKey:ChatId"`
}


// Message model
// @Description Message model
type Message struct {
	ID int `gorm:"primaryKey"`
	ChatId int `gorm:"not null"`
	Text string `gorm:"not null"`
	CreatedAt time.Time
}