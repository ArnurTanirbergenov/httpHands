package subscriptionrepository

import (
	"context"
	"httphands/internal/domain/model"
)

type CreateSubscription interface {
	Create(ctx context.Context, sub *model.Subscription) (string, error)
}
