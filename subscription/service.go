package subscription

import (
	"context"
	"errors"
	"time"
)

type SubscriptionInput struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserID      string `json:"user_id"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date,omitempty"`
}

type Service interface {
	Create(ctx context.Context, s SubscriptionInput) (string, error)
	Get(ctx context.Context, id string) (*Subscription, error)
	Update(ctx context.Context, id string, s SubscriptionInput) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]Subscription, error)
	Summary(ctx context.Context, userID string, serviceName string, from string, to string) (int, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, input SubscriptionInput) (string, error) {
	// Валидация входных данных
	if input.ServiceName == "" || input.Price <= 0 || input.UserID == "" || input.StartDate == "" {
		return "", errors.New("invalid input")
	}

	// Парсинг даты начала подписки
	start, err := time.Parse("01-2006", input.StartDate)
	if err != nil {
		return "", errors.New("invalid start date format, expected MM-YYYY")
	}

	// Парсинг даты окончания подписки
	var endPtr *time.Time
	if input.EndDate != "" {
		end, err := time.Parse("01-2006", input.EndDate)
		if err != nil {
			return "", errors.New("invalid end date format, expected MM-YYYY")
		}

		endPtr = &end
	}

	// Модель подписки
	sub := Subscription{
		ServiceName: input.ServiceName,
		Price:       input.Price,
		UserID:      input.UserID,
		StartDate:   start,
		EndDate:     endPtr,
	}

	id, err := s.repo.Create(ctx, sub)
	if err != nil {
		return "", err
	}

	return id, nil

}

func (s *service) Get(ctx context.Context, id string) (*Subscription, error) {
	if id == "" {
		return nil, errors.New("invalid id")
	}

	sub, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *service) Update(ctx context.Context, id string, input SubscriptionInput) error {
	if id == "" {
		return errors.New("id is required")
	}

	// Проверка на существование записи
	_, err := s.repo.Get(ctx, id)
	if err != nil {
		return errors.New("subscription not found")
	}

	// Валидация
	if input.ServiceName == "" || input.Price <= 0 || input.UserID == "" || input.StartDate == "" {
		return errors.New("invalid input")
	}

	// Парсинг даты начала подписки
	start, err := time.Parse("01-2006", input.StartDate)
	if err != nil {
		return errors.New("invalid start date format, expected MM-YYYY")
	}

	// Парсинг даты окончания подписки
	var endPtr *time.Time
	if input.EndDate != "" {
		end, err := time.Parse("01-2006", input.EndDate)
		if err != nil {
			return errors.New("invalid end date format, expected MM-YYYY")
		}
		endPtr = &end
	}

	// Модель подписки
	sub := Subscription{
		ID:          id,
		ServiceName: input.ServiceName,
		Price:       input.Price,
		UserID:      input.UserID,
		StartDate:   start,
		EndDate:     endPtr,
	}

	if err := s.repo.Update(ctx, sub); err != nil {
		return err
	}

	return nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("invalid id")
	}

	// Проверка на существование записи
	_, err := s.repo.Get(ctx, id)
	if err != nil {
		return errors.New("subscription not found")
	}

	return s.repo.Delete(ctx, id)
}

func (s *service) List(ctx context.Context) ([]Subscription, error) {
	subs, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	return subs, nil
}

// Вспомогательные функции
func monthDiff(a, b time.Time) int {
	return (b.Year()-a.Year())*12 + int(b.Month()) - int(a.Month())
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

//

func (s *service) Summary(ctx context.Context, userID string, serviceName string, from string, to string) (int, error) {
	if userID == "" || serviceName == "" || from == "" || to == "" {
		return 0, errors.New("invalid input")
	}

	// Парсинг дат from/to
	fromDate, err := time.Parse("01-2006", from)
	if err != nil {
		return 0, errors.New("invalid from date format, expected MM-YYYY")
	}

	toDate, err := time.Parse("01-2006", to)
	if err != nil {
		return 0, errors.New("invalid to date format, expected MM-YYYY")
	}

	// Получение всех подписок
	subs, err := s.repo.List(ctx)
	if err != nil {
		return 0, err
	}

	total := 0

	for _, sub := range subs {
		// Фильтрация по userID и serviceName

		if userID == "" && sub.UserID == "" {
			continue
		}
		if sub.ServiceName == "" || sub.ServiceName != serviceName {
			continue
		}

		// Определяем реальный период подписки
		subStart := sub.StartDate
		subEnd := sub.EndDate
		if subEnd == nil {
			tmp := toDate
			subEnd = &tmp
		}

		// Проверка пересечения периодов
		start := maxTime(subStart, fromDate)
		end := minTime(*subEnd, toDate)

		if end.Before(start) {
			continue
		}

		// Подсчет количества месяцев пересечения
		month := monthDiff(start, end) + 1

		total += month * sub.Price
	}

	return total, nil
}
