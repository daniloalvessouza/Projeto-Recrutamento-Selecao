package models

import "time"

type Application struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_user_vacancy" json:"userId"`
	User      User      `gorm:"foreignKey:UserID" json:"user"`
	VacancyID uint      `gorm:"not null;uniqueIndex:idx_user_vacancy" json:"vacancyId"`
	Vacancy   Vacancy   `gorm:"foreignKey:VacancyID" json:"vacancy"`
	Status    string    `gorm:"size:50;not null;default:'aplicado'" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}