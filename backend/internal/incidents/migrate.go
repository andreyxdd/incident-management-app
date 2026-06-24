package incidents

import "gorm.io/gorm"

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&UserModel{}, &IncidentModel{}); err != nil {
		return err
	}
	return seedUsersIfEmpty(db)
}

func seedUsersIfEmpty(db *gorm.DB) error {
	var n int64
	if err := db.Model(&UserModel{}).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	return db.Create(&seedUsers).Error
}
