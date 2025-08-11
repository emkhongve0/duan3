package flashsale

import (
	"context"
	"database/sql"
	"time"
)

type Usecase interface {
	Create(ctx context.Context, req CreateFlashSaleRequest) (*FlashSale, error)
	AddProduct(ctx context.Context, fsID int64, req AddProductRequest) (*FlashSaleProduct, error)
	GetActive(ctx context.Context) ([]FlashSaleView, error)
}

type Repository interface {
	Create(ctx context.Context, fs *FlashSale) error
	AddProduct(ctx context.Context, fsp *FlashSaleProduct) error
	GetByID(ctx context.Context, id int64) (*FlashSale, error)
	GetProductByVariant(ctx context.Context, fsID, variantID int64) (*FlashSaleProduct, error)
	GetActive(ctx context.Context, now time.Time) ([]FlashSale, error)
	GetProductsBySaleID(ctx context.Context, id int64) ([]FlashSaleProduct, error)
	GetActiveSaleForVariant(ctx context.Context, variantID int64, now time.Time) (*FlashSaleProduct, error)
	GetFlashSaleProductByID(ctx context.Context, id int64) (*FlashSaleProduct, error)
	IncrementSoldCount(tx *sql.Tx, id int64, quantity int) error
}
