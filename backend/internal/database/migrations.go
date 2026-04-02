package database

import (
	"recrutamento-backend/internal/models"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) error {
	migration := gormigrate.New(db, gormigrate.DefaultOptions, []*gormigrate.Migration{
		{
			ID: "2026040101_create_users",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.User{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&models.User{})
			},
		},
		{
			ID: "2026040102_create_vacancies",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.Vacancy{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&models.Vacancy{})
			},
		},
		{
			ID: "2026040103_create_applications",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.Application{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&models.Application{})
			},
		},
		{
			ID: "2026040104_add_user_role",
			Migrate: func(tx *gorm.DB) error {
				if err := tx.AutoMigrate(&models.User{}); err != nil {
					return err
				}

				return tx.Model(&models.User{}).
					Where("role = '' OR role IS NULL").
					Update("role", "candidate").Error
			},
			Rollback: func(tx *gorm.DB) error {
				return nil
			},
		},
		{
			ID: "2026040105_add_user_profile_fields",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.User{})
			},
			Rollback: func(tx *gorm.DB) error {
				return nil
			},
		},
		{
			ID: "2026040201_add_user_avatar_url",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.User{})
			},
			Rollback: func(tx *gorm.DB) error {
				return nil
			},
		},
		{
			ID: "2026040202_add_vacancy_status",
			Migrate: func(tx *gorm.DB) error {
				if err := tx.AutoMigrate(&models.Vacancy{}); err != nil {
					return err
				}

				return tx.Model(&models.Vacancy{}).
					Where("status = '' OR status IS NULL").
					Update("status", "aberta").Error
			},
			Rollback: func(tx *gorm.DB) error {
				return nil
			},
		},
		{
			ID: "2026040203_add_user_email_verification_fields",
			Migrate: func(tx *gorm.DB) error {
				if err := tx.AutoMigrate(&models.User{}); err != nil {
					return err
				}

				return tx.Model(&models.User{}).
					Where("email_verified = ?", false).
					Update("email_verified", true).Error
			},
			Rollback: func(tx *gorm.DB) error {
				return nil
			},
		},
		{
			ID: "2026040204_add_user_password_reset_fields",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.User{})
			},
			Rollback: func(tx *gorm.DB) error {
				return nil
			},
		},
	})

	return migration.Migrate()
}
