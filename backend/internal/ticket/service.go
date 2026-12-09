package ticket

import (
	"context"
	"strings"
)

type Service interface {
	List (ctx context.Context, filter TicketFilter) ([]Ticket, error)
	GetById(ctx context.Context, id uint) (*Ticket, error)
	Create(ctx context.Context, req CreateTicketRequest) (*Ticket, error)
	Update(ctx context.Context, id uint, req UpdateTicketRequest) (*Ticket, error)
	Delete(ctx context.Context, id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) List(ctx context.Context, filter TicketFilter) ([]Ticket, error) {
	filter.Search = strings.TrimSpace(filter.Search)
	return s.repo.FindAll(ctx, filter)
}

func (s *service) GetById(ctx context.Context, id uint) (*Ticket, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *service) Create(ctx context.Context, req CreateTicketRequest) (*Ticket, error) {
	t := &Ticket{
		Title: strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Type: req.Type,
		Priority: req.Priority,
		Status: "open",
		Reporter: strings.TrimSpace(req.Reporter),
		Assignee: strings.TrimSpace(req.Assignee),
	}

	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *service) Update(ctx context.Context, id uint, req UpdateTicketRequest) (*Ticket, error) {
	t, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		t.Title = strings.TrimSpace(*req.Title)
	}

	if req.Description != nil {
		t.Description = strings.TrimSpace(*req.Description)
	}

	if req.Type != nil {
		t.Type = *req.Type
	}

	if req.Priority != nil {
		t.Priority = *req.Priority
	}

	if req.Status != nil {
		t.Status = *req.Status
	}

	if req.Assignee != nil {
		t.Assignee = strings.TrimSpace(*req.Assignee)
	}

	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *service) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}