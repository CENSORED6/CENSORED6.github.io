package service

import (
	"fmt"
	"strings"

	"library/model"
	"library/repository"
)

type Userservice struct {
	repo *repository.Userrepository
}

func NewUserservice(repo *repository.Userrepository) *Userservice {
	return &Userservice{
		repo: repo,
	}
}

func (c *Userservice) CreatUser(Username string, Name string, Password string) (*model.User, error) {

	username := strings.TrimSpace(Username)
	name := strings.TrimSpace(Name)
	password := strings.TrimSpace(Password)

	if username == "" {
		return nil, ErrEmptyUsername
	}
	if name == "" {
		return nil, ErrEmptyName
	}
	if password == "" {
		return nil, ErrEmptyPassword
	}

	user := &model.User{
		Username: username,
		Name:     name,
		Password: password,
		Status:   "active",
	}

	err := c.repo.Creat(user)
	if err != nil {
		return user, fmt.Errorf("创建用户失败: %w", err)
	}
	return user, nil
}
func (c *Userservice) FindAllUsers() ([]model.User, error) {
	users, err := c.repo.FindAllUsers()
	if err != nil {
		return users, fmt.Errorf("查询用户列表失败: %w", err)
	}
	return users, nil
}

func (c *Userservice) Findbyiduser(id uint) (*model.User, error) {
	user, err := c.repo.Findbyiduser(id)

	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (c *Userservice) Findbyusername(username string) ([]model.User, error) {
	users, err := c.repo.Findbyusername(username)

	if err != nil {
		return nil, fmt.Errorf("按用户名查询用户失败: %w", err)
	}
	if len(users) == 0 {
		return nil, ErrUserNotFound
	}
	return users, nil
}

func (c *Userservice) Updateuser(ID uint, Name string, Password string) (*model.User, error) {
	name := strings.TrimSpace(Name)
	password := strings.TrimSpace(Password)

	if name == "" {
		return nil, ErrEmptyName
	}
	if password == "" {
		return nil, ErrEmptyPassword
	}

	user, err := c.repo.Findbyiduser(ID)
	if err != nil {
		return nil, fmt.Errorf("更新前查询用户失败: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	user.Name = name
	user.Password = password

	err = c.repo.Updateuser(user)
	if err != nil {
		return nil, fmt.Errorf("更新用户失败: %w", err)
	}

	return user, nil
}

func (c *Userservice) UpdateStatus(ID uint, status model.UserStatus) error {

	user, err := c.repo.Findbyiduser(ID)
	if err != nil {
		return fmt.Errorf("更新前查询用户失败: %w", err)
	}
	if user == nil {
		return ErrUserNotFound
	}

	user.Status = status

	err = c.repo.UpdateStatus(user.ID, user.Status)
	if err != nil {
		return fmt.Errorf("更新用户失败: %w", err)
	}

	return nil
}
