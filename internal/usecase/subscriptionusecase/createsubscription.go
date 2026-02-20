package subscriptionusecase

import (
	"context"
	"fmt"
	"httphands/internal/domain/model"
)

func (us *SubscriptionUseCase) CreateSubscription(ctx context.Context, input *model.Subscription) (string, error) {
	if input.Price < 0 {
		return "", fmt.Errorf("цена не может быть отрицательной")
	}
	id, err := us.subscriptionRepository.Create(ctx, input)
	return id, err

}
