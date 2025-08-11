package usecase

import (
	"context"
	"e-commerce-backend/internal/blacklist"
)

type BlacklistUsecase struct {
	repo blacklist.Repository
}

func NewBlacklistUsecase(repo blacklist.Repository) blacklist.Usecase {
	return &BlacklistUsecase{repo: repo}
}

// IsBlocked chỉ đơn giản là gọi xuống tầng repository.
func (uc *BlacklistUsecase) IsBlocked(ctx context.Context, itemType blacklist.BlacklistType, value string) (bool, error) {
	return uc.repo.IsBlocked(ctx, itemType, value)
}
