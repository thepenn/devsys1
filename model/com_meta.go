package model

type Meta struct {
	ID        int64 `json:"id"             gorm:"primarykey"`
	CreatedAt int64 `json:"created_at"     gorm:"autoCreateTime"`
	UpdatedAt int64 `json:"updated_at"     gorm:"autoCreateTime"`
	CreatedBy int64 `json:"created_by"     gorm:"type:varchar(50);not null"`
	UpdatedBy int64 `json:"updated_by"     gorm:"type:varchar(50);not null"`
}
