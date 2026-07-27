package models

import "time"

type Menu struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ParentId    *uint     `json:"parentId"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	Slug        string    `gorm:"type:text;uniqueIndex;not null" json:"slug"`
	Description string    `gorm:"type:text" json:"description,omitempty"`
	Icon        string    `gorm:"type:varchar(100)" json:"icon"`
	Path        string    `gorm:"type:text" json:"path"`
	MenuOrder   uint      `json:"MenuOrder"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
