package usecase

import (
	"context"
	"e-commerce-backend/internal/flashsale"
	"e-commerce-backend/internal/product" // Import để dùng repo
	"time"
)

type FlashSaleUsecase struct {
	fsRepo      flashsale.Repository
	productRepo product.ProductRepository // Phụ thuộc vào product repo để lấy thông tin
}

func NewFlashSaleUsecase(fsRepo flashsale.Repository, productRepo product.ProductRepository) *FlashSaleUsecase {
	return &FlashSaleUsecase{fsRepo: fsRepo, productRepo: productRepo}
}

func (uc *FlashSaleUsecase) Create(ctx context.Context, req flashsale.CreateFlashSaleRequest) (*flashsale.FlashSale, error) {
	fs := &flashsale.FlashSale{
		Name:      req.Name,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
	}
	if err := uc.fsRepo.Create(ctx, fs); err != nil {
		return nil, flashsale.ErrProductGeneric
	}
	return fs, nil
}

func (uc *FlashSaleUsecase) AddProduct(ctx context.Context, fsID int64, req flashsale.AddProductRequest) (*flashsale.FlashSaleProduct, error) {
	// 1. Kiểm tra sự tồn tại của chương trình sale
	fs, err := uc.fsRepo.GetByID(ctx, fsID)
	if err != nil {
		return nil, err // Lỗi CSDL
	}
	// Nhất quán: Repository trả về (nil, nil) khi không tìm thấy
	if fs == nil {
		return nil, flashsale.ErrNotFound
	}

	// 2. Kiểm tra sản phẩm đã có trong sale chưa (tách biệt logic)
	existing, err := uc.fsRepo.GetProductByVariant(ctx, fsID, req.ProductVariantID)
	if err != nil {
		return nil, err // Lỗi CSDL
	}
	if existing != nil {
		return nil, flashsale.ErrProductInSale // Sản phẩm đã tồn tại
	}

	// 3. Nếu mọi thứ ổn, tiến hành thêm sản phẩm
	fsp := &flashsale.FlashSaleProduct{
		FlashSaleID:      fsID,
		ProductVariantID: req.ProductVariantID,
		SalePrice:        req.SalePrice,
		Quantity:         req.Quantity,
	}

	if err := uc.fsRepo.AddProduct(ctx, fsp); err != nil {
		return nil, flashsale.ErrProductGeneric
	}
	return fsp, nil
}

func (uc *FlashSaleUsecase) GetActive(ctx context.Context) ([]flashsale.FlashSaleView, error) {
	now := time.Now()
	sales, err := uc.fsRepo.GetActive(ctx, now)
	if err != nil {
		return nil, flashsale.ErrProductGeneric
	}

	var saleViews []flashsale.FlashSaleView
	for _, s := range sales {
		// Nhất quán: Fetch con trong vòng lặp
		products, err := uc.fsRepo.GetProductsBySaleID(ctx, s.ID)
		if err != nil {
			continue // Bỏ qua nếu lỗi
		}

		view := flashsale.FlashSaleView{
			ID:        s.ID,
			Name:      s.Name,
			StartTime: s.StartTime,
			EndTime:   s.EndTime,
			Products:  []flashsale.FlashSaleProductView{},
		}

		for _, p := range products {
			// Lấy thông tin chi tiết từ Product repo
			variant, err := uc.productRepo.GetVariantByID(ctx, p.ProductVariantID)
			if err != nil || variant == nil {
				continue
			}
			productInfo, err := uc.productRepo.GetByID(variant.ProductID)
			if err != nil || productInfo == nil {
				continue
			}

			// Lấy ảnh chính của sản phẩm cha
			var primaryImage *string
			for _, img := range productInfo.Images {
				if img.IsPrimary {
					primaryImage = &img.ImageURL
					break
				}
			}

			productView := flashsale.FlashSaleProductView{
				FlashSaleProductID: p.ID,
				VariantID:          p.ProductVariantID,
				ProductName:        productInfo.Name,
				VariantSKU:         variant.SKU,
				VariantImage:       primaryImage,
				OriginalPrice:      variant.OriginalPrice,
				SalePrice:          p.SalePrice,
				Quantity:           p.Quantity,
				SoldQuantity:       p.SoldQuantity,
			}
			view.Products = append(view.Products, productView)
		}
		saleViews = append(saleViews, view)
	}

	return saleViews, nil
}
