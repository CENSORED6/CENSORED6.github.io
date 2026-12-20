package repository

import (
	"errors"
	"fmt"

	"library/model"

	"gorm.io/gorm"
)

type Userrepository struct {
	db *gorm.DB
}

func NewUserrepository(db *gorm.DB) *Userrepository {
	return &Userrepository{db: db}
}

func (r *Userrepository) Creat(user *model.User) error {
	if err := r.db.Create(user).Error; err != nil {
		return fmt.Errorf("创建用户失败: %w", err)
	}
	return nil
}

func (r *Userrepository) FindAllUsers() ([]model.User, error) {
	var users []model.User
	if err := r.db.Find(&users).Error; err != nil {
		return nil, fmt.Errorf("查询用户列表失败: %w", err)
	}
	return users, nil
}

func (r *Userrepository) Findbyiduser(id uint) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	return &user, nil
}

func (r *Userrepository) Findbyusername(username string) ([]model.User, error) {
	var users []model.User
	if err := r.db.Where("username = ?", username).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("按用户名查询用户失败: %w", err)
	}
	return users, nil
}

func (r *Userrepository) Updateuser(user *model.User) error {
	err := r.db.Model(user).Updates(map[string]any{
		"name":     user.Name,
		"password": user.Password,
	}).Error
	if err != nil {
		return fmt.Errorf("更新用户失败: %w", err)
	}
	return nil
}
func (r *Userrepository) UpdateStatus(id uint, status model.UserStatus) error {
	var user model.User
	if err := r.db.Where("id = ?", id).First(&user).Error; err != nil {
		return fmt.Errorf("id查询失败: %w", err)
	}
	user.Status = status

	err := r.db.Model(user).Updates(map[string]any{
		"status": user.Status,
	}).Error
	if err != nil {
		return fmt.Errorf("更新用户状态失败: %w", err)
	}
	return nil
}
