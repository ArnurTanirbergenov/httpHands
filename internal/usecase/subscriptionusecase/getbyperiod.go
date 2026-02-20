package subscriptionusecase

import (
	"context"
	"httphands/internal/domain/model"
	"time"
)

func (us *SubscriptionUseCase) GetByPeriod(ctx context.Context, input *model.GetByPeriodIn) (int, error) {

	periodEnd := time.Now()
	if input.EndDate != nil {
		periodEnd = *input.EndDate
	}

	if input.EndDate == nil {
		input.EndDate = &periodEnd
	}
	subs, err := us.subscriptionRepository.GetByPeriod(ctx, input)
	if err != nil {
		return 0, err
	}

	total := 0

	for _, sub := range subs {
		payStart := sub.StartDate
		if input.StartDate.After(payStart) {
			payStart = input.StartDate
		}
		payEnd := time.Now()
		if input.EndDate != nil {
			payEnd = *input.EndDate
		}
		if sub.EndDate != nil && sub.EndDate.Before(payEnd) {
			payEnd = *sub.EndDate
		}
		if payEnd.After(payStart) {
			months := countMonths(payStart, payEnd)
			if months > 0 {
				total += sub.Price * months
			}
		}
	}

	return total, nil
}

func countMonths(start, end time.Time) int {
	years := end.Year() - start.Year()
	months := int(end.Month()) - int(start.Month())
	totalMonths := years*12 + months
	if totalMonths == 0 && end.After(start) {
		return 1
	}
	return totalMonths
}
