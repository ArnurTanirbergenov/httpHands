package subscriptionrepository

import (
	"context"
	"httphands/internal/domain/model"
)

type CrudSubscription interface {
	GetByID(ctx context.Context, id string) (*model.Subscription, error)
	Delete(ctx context.Context, id string) error
	Update(ctx context.Context, sub *model.Subscription) error
}
