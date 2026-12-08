package repo

import (
	"typun/internal/model"
)

// ---- 用户 ----

func (s *Store) UserByName(name string) (model.User, error) {
	var u model.User
	err := s.db.Where("name = ?", name).First(&u).Error
	return u, err
}

func (s *Store) UserByID(id uint) (model.User, error) {
	var u model.User
	err := s.db.First(&u, id).Error
	return u, err
}

func (s *Store) AllUsers() []model.User {
	var list []model.User
	s.db.Order("id asc").Find(&list)
	return list
}

func (s *Store) CountUsers() int64 {
	var n int64
	s.db.Model(&model.User{}).Count(&n)
	return n
}

func (s *Store) CreateUser(u *model.User) error { return s.db.Create(u).Error }

func (s *Store) UpdateUser(u *model.User) error { return s.db.Save(u).Error }

func (s *Store) DeleteUser(id uint) error {
	return s.db.Delete(&model.User{}, id).Error
}
