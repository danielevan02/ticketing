package ticket

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type Repository interface {
	FindAll(ctx context.Context, filter TicketFilter) ([]Ticket, error)
	FindByID(ctx context.Context, id uint) (*Ticket, error)
	Create(ctx context.Context, t *Ticket) error
	Update(ctx context.Context, t *Ticket) error
	Delete(ctx context.Context, id uint) error 
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindAll(ctx context.Context, filter TicketFilter) ([]Ticket, error) {
	tickets := []Ticket{}

	query := r.db.WithContext(ctx).Model(&Ticket{})

	if filter.Status != "" {
		query = query.Where("status = ?",  filter.Status)
	}

	if filter.Priority != "" {
		query = query.Where("priority = ?", filter.Priority)
	}

	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}

	if filter.Search != "" {
		pattern := "%" + filter.Search + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ? OR reporter ILIKE ? OR assignee ILIKE ?", pattern, pattern, pattern, pattern)
	}

	if err := query.Order("created_at DESC").Find(&tickets).Error; 
	err != nil {
		return nil, fmt.Errorf("repository.FindAll: %w", err)
	}

	return tickets, nil

}	

func (r *repository) FindByID(ctx context.Context, id uint) (*Ticket, error) {
	var t Ticket 
	err := r.db.WithContext(ctx).First(&t, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTicketNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository.FindById: %w", err)
	}
	return &t, nil
}

func (r *repository) Create(ctx context.Context, t *Ticket) error {
	if err := r.db.WithContext(ctx).Create(t).Error; err != nil {
		return fmt.Errorf("repository.Create: %w", err)
	}
	return nil
}

func (r *repository) Update(ctx context.Context, t *Ticket) error {
	if err := r.db.WithContext(ctx).Save(t).Error; err != nil {
		return fmt.Errorf("repository.Update: %w", err)
	}
	return nil
}

func (r *repository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&Ticket{}, id)
	if res.Error != nil {
		return fmt.Errorf("repository.Delete: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrTicketNotFound
	}
	return nil
}