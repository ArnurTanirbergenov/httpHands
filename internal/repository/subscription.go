package repository

import (
	"context"
	"database/sql"
	"fmt"
	domainErr "httphands/internal/domain/error"
	"httphands/internal/domain/model"
)

type SubscriptionPostgres struct {
	db *sql.DB
}

func NewSubscriptionPostgres(db *sql.DB) *SubscriptionPostgres {
	return &SubscriptionPostgres{
		db: db,
	}
}

func (r *SubscriptionPostgres) Create(ctx context.Context, sub *model.Subscription) (string, error) {

	query := `
		INSERT INTO subscription (user_id, service_name, price, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	var id string
	err := r.db.QueryRowContext(ctx,
		query,
		sub.UserID,
		sub.ServiceName,
		sub.Price,
		sub.StartDate,
		sub.EndDate,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("failed to create subscription: %w", err)
	}
	return id, nil
}

func (r *SubscriptionPostgres) GetByPeriod(ctx context.Context, getBy *model.GetByPeriodIn) ([]model.Subscription, error) {
	var subscriptionsList []model.Subscription
	query := `
		SELECT id, user_id, service_name, price, start_date, end_date
		FROM subscription 
		WHERE user_id = $1
		AND (start_date is NULL OR start_date <= $3)
		AND (end_date IS NULL OR end_date >= $2)
		AND (service_name = $4 OR $4 = '')
	`
	rows, err := r.db.QueryContext(ctx, query, getBy.UserID, getBy.StartDate, getBy.EndDate, getBy.ServiceName)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domainErr.ErrNotFound
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var tempSubscription model.Subscription
		if err := rows.Scan(
			&tempSubscription.ID,
			&tempSubscription.UserID,
			&tempSubscription.ServiceName,
			&tempSubscription.Price,
			&tempSubscription.StartDate,
			&tempSubscription.EndDate,
		); err != nil {
			return nil, err
		}
		subscriptionsList = append(subscriptionsList, tempSubscription)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return subscriptionsList, err
}

func (r *SubscriptionPostgres) Update(ctx context.Context, sub *model.Subscription) error {
	query := `
        UPDATE subscription 
        SET service_name=$1, price=$2, start_date=$3, end_date=$4
        WHERE id=$5
    `
	result, err := r.db.ExecContext(ctx, query,
		sub.ServiceName, sub.Price, sub.StartDate, sub.EndDate, sub.ID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return domainErr.ErrNotFound
		}
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domainErr.ErrNotFound
	}

	return nil
}

func (r *SubscriptionPostgres) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM subscription WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return domainErr.ErrNotFound
		}
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domainErr.ErrNotFound
	}
	return nil
}

func (r *SubscriptionPostgres) GetByID(ctx context.Context, id string) (*model.Subscription, error) {

	var sub model.Subscription
	query := `SELECT id, user_id, ... FROM subscription WHERE id = $1`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&sub.ID,
		&sub.UserID,
		&sub.ServiceName,
		&sub.Price,
		&sub.StartDate,
		&sub.EndDate,
	)
	if err == sql.ErrNoRows {
		return nil, domainErr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &sub, err
}
