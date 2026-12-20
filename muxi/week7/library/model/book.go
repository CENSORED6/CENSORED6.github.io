package model

import "time"

type Book struct {
    ID             uint      `json:"id" gorm:"primaryKey"`
    Title          string    `json:"title" gorm:"size:200;not null"`
    Author         string    `json:"author" gorm:"size:100;not null"`
    ISBN           string    `json:"isbn" gorm:"size:20;uniqueIndex;not null"`
    TotalCount     int       `json:"total_count" gorm:"not null;default:0"`
    AvailableCount int       `json:"available_count" gorm:"not null;default:0"`
    CreatedAt      time.Time `json:"created_at"`
    UpdatedAt      time.Time `json:"updated_at"`
}