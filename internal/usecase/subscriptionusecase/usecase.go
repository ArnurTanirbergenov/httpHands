package subscriptionusecase

import (
	"httphands/internal/domain/repository/subscriptionrepository"
)

type subscriptionRepository interface {
	subscriptionrepository.CreateSubscription
	subscriptionrepository.GetByPeriod
	subscriptionrepository.CrudSubscription
}

type SubscriptionUseCase struct {
	subscriptionRepository subscriptionRepository
}

func NewSubscriptionUseCase(subscriptionRepository subscriptionRepository) *SubscriptionUseCase {
	return &SubscriptionUseCase{
		subscriptionRepository: subscriptionRepository,
	}
}
