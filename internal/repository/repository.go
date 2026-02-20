package repository

import "database/sql"

type Repository struct {
	Subscription *SubscriptionPostgres
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		Subscription: NewSubscriptionPostgres(db),
	}
}
