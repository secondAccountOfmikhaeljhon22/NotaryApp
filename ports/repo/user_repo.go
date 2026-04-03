package ports

import (
	"errors"
	"fmt"
	"notarisapp/domain/entities"

	"gorm.io/gorm"
)

type UserPort struct {
	db *gorm.DB
}

func NewUserPort(db *gorm.DB) *UserPort {
	return &UserPort{db: db}
}

func (up *UserPort) CreateUser(user *entities.User) error {
	return up.db.Create(user).Error
}

func (up *UserPort) FindUserByEmailOrUsername(value string) (*entities.User, error) {
	var user entities.User

	err := up.db.
		Where("email = ? OR username = ?", value, value).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (up *UserPort) SaveVerifyCode(code *entities.VerifyCode) error {
	return up.db.Create(code).Error
}

func (up *UserPort) CheckVerify(email string) error {
	var user entities.User

	result := up.db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("user with email %s not found", email)
		}
		return result.Error
	}

	if !user.IsVerified {
		return fmt.Errorf("user with email %s is not verified", email)
	}

	return nil
}

func (up *UserPort) FindActiveVerifyCode(userID uint, otpCode string) (*entities.VerifyCode, error) {
	var verifyCode entities.VerifyCode

	err := up.db.
		Where("user_id = ? AND code = ? AND type = ?", userID, otpCode, entities.CodeTypeRegister).Where("deleted_at IS NULL").
		First(&verifyCode).Error

	if err != nil {
		return nil, err
	}

	return &verifyCode, nil
}

func (up *UserPort) UpdateUserVerificationStatus(userID uint, isVerified bool) error {
	return up.db.Model(&entities.User{}).
		Where("id = ?", userID).
		Update("is_verified", isVerified).Error
}

func (up *UserPort) DeleteAllVerifyCodesByType(userID uint, codeType string) error {
	return up.db.
		Where("user_id = ? AND type = ?", userID, codeType).
		Delete(&entities.VerifyCode{}).Error
}

func (up *UserPort) SaveForgotPasswordCode(code *entities.VerifyCode) error {
	return up.db.Create(code).Error
}

func (up *UserPort) FindForgotPasswordCode(userID uint, code string) (*entities.VerifyCode, error) {
	var vc entities.VerifyCode

	err := up.db.
		Where("user_id = ? AND code = ? AND type = ?", userID, code, entities.CodeTypeForgotPassword).
		Where("deleted_at IS NULL").
		First(&vc).Error

	if err != nil {
		return nil, err
	}

	return &vc, nil
}

func (up *UserPort) DeleteForgotPasswordCode(id uint) error {
	return up.db.Delete(&entities.VerifyCode{}, id).Error
}

func (up *UserPort) DeleteAllForgotPasswordCodes(userID uint) error {
	return up.db.
		Where("user_id = ? AND type = ?", userID, entities.CodeTypeForgotPassword).
		Delete(&entities.VerifyCode{}).Error
}

func (up *UserPort) UpdatePassword(userID uint, hashed string) error {
	return up.db.Model(&entities.User{}).
		Where("id = ?", userID).
		Update("password", hashed).Error
}
