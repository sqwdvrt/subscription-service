package subscription

import (
	"context"
	"proj2/pkg/logger"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, s Subscription) (string, error)
	Get(ctx context.Context, id string) (*Subscription, error)
	Update(ctx context.Context, s Subscription) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]Subscription, error)
}

type repo struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repo{db: db}
}

func (r *repo) Create(ctx context.Context, s Subscription) (string, error) {
	logger.Log.Debug().
		Str("service_name", s.ServiceName).
		Str("user_id", s.UserID).
		Int("price", s.Price).
		Msg("Repository: inserting subscription")

	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
		 `

	var id string

	err := r.db.QueryRow(ctx, query,
		s.ServiceName,
		s.Price,
		s.UserID,
		s.StartDate,
		s.EndDate,
	).Scan(&id)

	if err != nil {
		logger.Log.Error().Err(err).Msg("Repository: failed to insert subscription")
		return "", err
	}
	return id, nil

}
func (r *repo) Get(ctx context.Context, id string) (*Subscription, error) {
	logger.Log.Debug().Str("id", id).Msg("Repository: fetching subscription")

	query := `
		SELECT id, service_name, price, user_id, start_date, end_date	
		FROM subscriptions
		WHERE id = $1
		LIMIT 1
`
	row := r.db.QueryRow(ctx, query, id)

	var s Subscription
	err := row.Scan(
		&s.ID,
		&s.ServiceName,
		&s.Price,
		&s.UserID,
		&s.StartDate,
		&s.EndDate,
	)

	if err != nil {
		logger.Log.Error().Err(err).Str("id", id).Msg("Repository: Get failed")
		return nil, err
	}

	logger.Log.Debug().Str("id", id).Msg("Repository: subscription loaded")
	return &s, nil
}

func (r *repo) Update(ctx context.Context, s Subscription) error {
	logger.Log.Debug().Str("id", s.ID).Msg("Repository: updating subscription")

	query := `
		UPDATE subscriptions 
		SET service_name = $1, 
		    price = $2, 
		    user_id = $3, 
		    start_date = $4, 
		    end_date = $5
		WHERE id = $6
	`

	_, err := r.db.Exec(ctx, query,
		s.ServiceName,
		s.Price,
		s.UserID,
		s.StartDate,
		s.EndDate,
		s.ID,
	)

	if err != nil {
		logger.Log.Error().Err(err).Str("id", s.ID).Msg("Repository: Update failed")
		return err
	}

	logger.Log.Debug().Str("id", s.ID).Msg("Repository: subscription updated")
	return nil
}

func (r *repo) Delete(ctx context.Context, id string) error {
	logger.Log.Debug().Str("id", id).Msg("Repository: deleting subscription")

	query := `DELETE FROM subscriptions WHERE id = $1`

	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		logger.Log.Error().Err(err).Str("id", id).Msg("Repository: Delete failed")
		return err
	}
	
	logger.Log.Debug().Str("id", id).Msg("Repository: subscription deleted")

	return nil
}

func (r *repo) List(ctx context.Context) ([]Subscription, error) {
	logger.Log.Debug().Msg("Repository: selecting all subscriptions")

	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		logger.Log.Error().Err(err).Msg("Repository: List query failed")
		return nil, err
	}

	defer rows.Close()

	var subs []Subscription
	for rows.Next() {
		var s Subscription
		err := rows.Scan(
			&s.ID,
			&s.ServiceName,
			&s.Price,
			&s.UserID,
			&s.StartDate,
			&s.EndDate,
		)
		if err != nil {
			logger.Log.Error().Err(err).Msg("Repository: row scan failed")
			return nil, err
		}
		subs = append(subs, s)
	}

	if err := rows.Err(); err != nil {
		logger.Log.Error().Err(err).Msg("Repository: row scan failed")
		return nil, err
	}
	logger.Log.Debug().Int("count", len(subs)).Msg("Repository: subscriptions loaded")

	return subs, nil
}
