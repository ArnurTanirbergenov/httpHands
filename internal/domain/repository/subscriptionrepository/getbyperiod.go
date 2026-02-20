package subscriptionrepository

import (
	"context"
	"httphands/internal/domain/model"
)

type GetByPeriod interface {
	GetByPeriod(ctx context.Context, getBy *model.GetByPeriodIn) ([]model.Subscription, error)
}
