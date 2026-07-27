package pivot

import "time"

type MenuRole struct {
	Id        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleId    uint      `gorm:"not null;uniqueIndex:idx_menu_role" json:"role_id"`
	MenuId    uint      `gorm:"not null;uniqueIndex:idx_menu_role" json:"menu_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
