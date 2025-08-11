package usecase

import (
	"context"
	"e-commerce-backend/internal/product"
)

type ProductUsecase struct {
	productRepo product.ProductRepository
}

func NewProductUsecase(repo product.ProductRepository) product.ProductUsecaseInterface {
	return &ProductUsecase{productRepo: repo}
}

func (uc *ProductUsecase) CreateProduct(req product.CreateProductRequest) (*product.Product, error) {
	var variants []product.ProductVariant
	for _, vReq := range req.Variants {
		variants = append(variants, product.ProductVariant{
			SKU:           vReq.SKU,
			Color:         vReq.Color,
			Size:          vReq.Size,
			OriginalPrice: vReq.OriginalPrice,
			SalePrice:     vReq.SalePrice,
		})
	}

	var images []product.ProductImage
	for _, iReq := range req.Images {
		images = append(images, product.ProductImage{
			ImageURL:  iReq.ImageURL,
			IsPrimary: iReq.IsPrimary,
		})
	}

	newProduct := &product.Product{
		Name:              req.Name,
		Description:       req.Description,
		Material:          req.Material,
		UsageInstructions: req.UsageInstructions,
		Variants:          variants,
		Images:            images,
	}

	if err := uc.productRepo.Create(newProduct); err != nil {
		return nil, product.ErrCannotCreateProduct
	}
	return newProduct, nil
}

func (uc *ProductUsecase) GetProductDetails(ctx context.Context, id int64) (*product.Product, error) {
	p, err := uc.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, product.ErrProductNotFound
	}
	return p, nil
}

func (uc *ProductUsecase) ListProducts(ctx context.Context, limit, offset int) ([]product.Product, error) {
	products, err := uc.productRepo.GetAll(limit, offset)
	if err != nil {
		return nil, product.ErrCannotListProducts
	}
	return products, nil
}

func (uc *ProductUsecase) UpdateProduct(ctx context.Context, id int64, req product.UpdateProductRequest) (*product.Product, error) {
	// Logic tương tự CreateProduct, nhưng đầu tiên phải GetByID để đảm bảo sản phẩm tồn tại
	// (Phần này có thể được hoàn thiện chi tiết hơn sau)
	existingProduct, err := uc.productRepo.GetByID(id)
	if err != nil {
		return nil, product.ErrCannotListProducts
	}
	if existingProduct == nil {
		return nil, product.ErrProductNotFound
	}
	// ... (Code cập nhật các trường và các bảng liên quan) ...
	// return uc.productRepo.Update(existingProduct)
	if err := uc.productRepo.Update(existingProduct); err != nil {
		return nil, product.ErrCannotUpdateProduct
	}
	return existingProduct, nil
}

func (uc *ProductUsecase) DeleteProduct(ctx context.Context, id int64) error {
	existingProduct, err := uc.productRepo.GetByID(id)
	if err != nil {
		return err
	}
	if existingProduct == nil {
		return product.ErrProductNotFound
	}
	if err := uc.productRepo.Delete(id); err != nil {
		return product.ErrCannotDeleteProduct
	}
	return nil
}

func (uc *ProductUsecase) GetSuggestedProducts(productID int64) ([]product.Product, error) {
	const limit = 8 // Mặc định gợi ý 8 sản phẩm
	// Đảm bảo lời gọi này không có context
	return uc.productRepo.GetSuggestedProducts(productID, limit)
}

func (uc *ProductUsecase) RecordProductView(ctx context.Context, userID, productID int64) error {
	return uc.productRepo.RecordProductView(ctx, userID, productID)
}
