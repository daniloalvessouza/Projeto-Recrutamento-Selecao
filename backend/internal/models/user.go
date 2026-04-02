package models

import "time"

type User struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	Email        string        `gorm:"size:255;uniqueIndex;not null" json:"email"`
	Role         string        `gorm:"size:20;not null;default:candidate" json:"role"`
	FullName     string        `gorm:"size:255" json:"fullName"`
	Phone        string        `gorm:"size:50" json:"phone"`
	Location     string        `gorm:"size:255" json:"location"`
	Headline     string        `gorm:"size:255" json:"headline"`
	Summary      string        `gorm:"type:text" json:"summary"`
	Skills       string        `gorm:"type:text" json:"skills"`
	ExperienceYears int        `gorm:"default:0" json:"experienceYears"`
	Education    string        `gorm:"type:text" json:"education"`
	PortfolioURL string        `gorm:"size:255" json:"portfolioUrl"`
	LinkedinURL  string        `gorm:"size:255" json:"linkedinUrl"`
	AvatarURL    string        `gorm:"size:255" json:"avatarUrl"`
	EmailVerified bool         `gorm:"not null;default:true" json:"emailVerified"`
	EmailVerificationCodeHash string `gorm:"size:255" json:"-"`
	EmailVerificationExpiresAt *time.Time `json:"-"`
	PasswordResetCodeHash string `gorm:"size:255" json:"-"`
	PasswordResetExpiresAt *time.Time `json:"-"`
	PasswordHash string        `gorm:"size:255;not null" json:"-"`
	Vacancies    []Vacancy     `gorm:"foreignKey:CreatedByID" json:"-"`
	Applications []Application `gorm:"foreignKey:UserID" json:"-"`
	CreatedAt    time.Time     `json:"createdAt"`
	UpdatedAt    time.Time     `json:"updatedAt"`
}