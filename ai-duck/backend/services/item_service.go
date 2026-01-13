package services

import (
	"backend/models"
	"errors"
)

type ItemService interface {
	GetAll() ([]models.Item, error)
	GetByID(id string) (models.Item, error)
	Create(item models.Item) (models.Item, error)
}

type itemService struct {
	items []models.Item
}

func NewItemService() ItemService {
	// Initialize with some dummy data
	return &itemService{
		items: []models.Item{
			{ID: "1", Name: "Coffee", Price: 50},
			{ID: "2", Name: "Tea", Price: 30},
		},
	}
}

func (s *itemService) GetAll() ([]models.Item, error) {
	return s.items, nil
}

func (s *itemService) GetByID(id string) (models.Item, error) {
	for _, item := range s.items {
		if item.ID == id {
			return item, nil
		}
	}
	return models.Item{}, errors.New("item not found")
}

func (s *itemService) Create(item models.Item) (models.Item, error) {
	s.items = append(s.items, item)
	return item, nil
}
