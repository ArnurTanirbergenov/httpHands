package subscriptionusecase

import (
	"context"
	"httphands/internal/domain/model"
)

func (us *SubscriptionUseCase) Update(ctx context.Context, sub *model.Subscription) error {

	return us.subscriptionRepository.Update(ctx, sub)
}

func (us *SubscriptionUseCase) Delete(ctx context.Context, id string) error {
	return us.subscriptionRepository.Delete(ctx, id)
}

func (us *SubscriptionUseCase) GetByID(ctx context.Context, id string) (*model.Subscription, error) {
	return us.subscriptionRepository.GetByID(ctx, id)
}
