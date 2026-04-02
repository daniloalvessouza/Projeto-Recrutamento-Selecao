package models

import "time"

type Vacancy struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	Title        string        `gorm:"size:150;not null" json:"title"`
	Description  string        `gorm:"type:text;not null" json:"description"`
	Location     string        `gorm:"size:120;not null" json:"location"`
	WorkModel    string        `gorm:"size:60;not null" json:"workModel"`
	Status       string        `gorm:"size:30;not null;default:aberta" json:"status"`
	CreatedByID  uint          `gorm:"not null;index" json:"createdById"`
	CreatedBy    User          `gorm:"foreignKey:CreatedByID" json:"createdBy"`
	Applications []Application `gorm:"foreignKey:VacancyID" json:"applications,omitempty"`
	CreatedAt    time.Time     `json:"createdAt"`
	UpdatedAt    time.Time     `json:"updatedAt"`
}