package repository

import (
	"errors"
	"fmt"

	"library/model"

	"gorm.io/gorm"
)

type Bookrepository struct {
	db *gorm.DB
}

func NewBookrepository(db *gorm.DB) *Bookrepository {
	return &Bookrepository{db: db}
}

func (r *Bookrepository) Creat(book *model.Book) error {
	if err := r.db.Create(book).Error; err != nil {
		return fmt.Errorf("创建图书失败: %w", err)
	}
	return nil
}

func (r *Bookrepository) FindAll() ([]model.Book, error) {
	var books []model.Book
	if err := r.db.Find(&books).Error; err != nil {
		return nil, fmt.Errorf("查询图书列表失败: %w", err)
	}
	return books, nil
}

func (r *Bookrepository) Findbyid(id uint) (*model.Book, error) {
	var book model.Book
	err := r.db.First(&book, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询图书失败: %w", err)
	}
	return &book, nil
}

func (r *Bookrepository) Findbytitle(title string) ([]model.Book, error) {
	var books []model.Book
	if err := r.db.Where("title = ?", title).Find(&books).Error; err != nil {
		return nil, fmt.Errorf("按书名查询图书失败: %w", err)
	}
	return books, nil
}

func (r *Bookrepository) Searchbytitle(title string) ([]model.Book, error) {
	var books []model.Book
	if err := r.db.Where("title LIKE ?", "%"+title+"%").Find(&books).Error; err != nil {
		return nil, fmt.Errorf("搜索图书失败: %w", err)
	}
	return books, nil
}

func (r *Bookrepository) Upadate(book *model.Book) error {
	err := r.db.Model(book).Updates(map[string]any{
		"title":           book.Title,
		"author":          book.Author,
		"isbn":            book.ISBN,
		"total_count":     book.TotalCount,
		"available_count": book.AvailableCount,
	}).Error
	if err != nil {
		return fmt.Errorf("更新图书失败: %w", err)
	}
	return nil
}

func (r *Bookrepository) Delete(id uint) (bool, error) {
	res := r.db.Where("id = ? AND available_count = total_count", id).Delete(&model.Book{})
	if res.Error != nil {
		return false, fmt.Errorf("删除图书失败: %w", res.Error)
	}
	return res.RowsAffected > 0, nil
}
