package models

import (
    "time"

    "gorm.io/gorm"
)

type Category struct {
    ID        uint           `gorm:"primaryKey"`
    Slug      string         `gorm:"unique;not null"`
    Name      string         `gorm:"unique;not null"`
    Enabled   bool           `gorm:"default:true"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt
}