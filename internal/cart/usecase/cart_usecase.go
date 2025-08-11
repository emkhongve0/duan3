package usecase

import (
	"context"
	"database/sql"
	"e-commerce-backend/internal/cart"
	"e-commerce-backend/internal/flashsale" // Thêm dependency
	"e-commerce-backend/internal/product"   // Thêm dependency
	"time"
)

type CartUsecase struct {
	cartRepo    cart.Repository
	productRepo product.ProductRepository
	fsRepo      flashsale.Repository // Dependency mới cho Flash Sale
}

// NewCartUsecase đã được cập nhật để nhận thêm FlashSale Repository
func NewCartUsecase(cartRepo cart.Repository, productRepo product.ProductRepository, fsRepo flashsale.Repository) *CartUsecase {
	return &CartUsecase{
		cartRepo:    cartRepo,
		productRepo: productRepo,
		fsRepo:      fsRepo,
	}
}

// AddToCart đã được cập nhật để xử lý Flash Sale
func (uc *CartUsecase) AddToCart(ctx context.Context, userID int64, req cart.AddToCartRequest) error {
	// 1. Lấy hoặc tạo giỏ hàng cho người dùng (nhất quán với logic của bạn)
	userCart, err := uc.cartRepo.GetByUserID(userID)
	if err != nil {
		if err == sql.ErrNoRows {
			userCart, err = uc.cartRepo.Create(userID)
			if err != nil {
				return err
			}
		} else {
			return err
		}
	}

	// 2. Kiểm tra xem sản phẩm có tồn tại không
	variant, err := uc.productRepo.GetVariantByID(ctx, req.ProductVariantID)
	if err != nil || variant == nil {
		return cart.ErrProductNotFound
	}

	// 3. Logic xử lý Flash Sale
	var flashSaleProductID *int64 = nil
	activeSale, _ := uc.fsRepo.GetActiveSaleForVariant(ctx, req.ProductVariantID, time.Now())

	if activeSale != nil { // Nếu sản phẩm đang được sale
		remainingStock := activeSale.Quantity - activeSale.SoldQuantity
		if req.Quantity > remainingStock {
			return cart.ErrOutOfStock // Hoặc một lỗi cụ thể hơn "Hết hàng sale"
		}
		flashSaleProductID = &activeSale.ID
	}
	// Nếu không sale, bạn có thể thêm logic kiểm tra kho thông thường ở đây

	// 4. Kiểm tra sản phẩm đã có trong giỏ chưa và cập nhật/thêm mới
	existingItem, err := uc.cartRepo.GetItemByCartAndVariant(userCart.ID, req.ProductVariantID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if existingItem != nil {
		// Cập nhật số lượng (nhất quán với logic của bạn)
		newQuantity := existingItem.Quantity + req.Quantity
		err = uc.cartRepo.UpdateItemQuantityByID(existingItem.ID, newQuantity)
	} else {
		// Thêm sản phẩm mới vào giỏ
		newItem := &cart.CartItem{
			CartID:             userCart.ID,
			ProductVariantID:   req.ProductVariantID,
			Quantity:           req.Quantity,
			FlashSaleProductID: flashSaleProductID, // Lưu lại ID của sale (nếu có)
		}
		err = uc.cartRepo.AddItem(newItem)
	}
	return err
}

// GetCart đã được cập nhật để tính giá động và trả về CartView
func (uc *CartUsecase) GetCartView(ctx context.Context, userID int64) (*cart.CartView, error) {
	// 1. Lấy giỏ hàng gốc từ CSDL (nhất quán với logic của bạn)
	userCart, err := uc.cartRepo.GetByUserID(userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, cart.ErrCartNotFound
		}
		return nil, err
	}

	// 2. Chuẩn bị "khung nhìn" (View) để trả về
	cartView := &cart.CartView{
		ID:          userCart.ID,
		UserID:      userCart.UserID,
		Items:       []cart.CartItemView{},
		TotalAmount: 0,
	}
	if userCart.Items == nil {
		return cartView, nil // Trả về giỏ hàng rỗng nếu không có sản phẩm
	}

	// 3. Lặp qua từng sản phẩm để tính giá và lấy thông tin chi tiết
	for _, item := range userCart.Items {
		var currentPrice float64
		isFlashSale := false

		// 3.1. Lấy giá sản phẩm (ưu tiên flash sale)
		if item.FlashSaleProductID != nil {
			fsProduct, _ := uc.fsRepo.GetFlashSaleProductByID(ctx, *item.FlashSaleProductID)
			if fsProduct != nil {
				// Kiểm tra lại thời gian sale một lần nữa cho chắc chắn
				fs, _ := uc.fsRepo.GetByID(ctx, fsProduct.FlashSaleID)
				now := time.Now()
				if fs != nil && (now.After(fs.StartTime) || now.Equal(fs.StartTime)) && now.Before(fs.EndTime) {
					currentPrice = fsProduct.SalePrice
					isFlashSale = true
				}
			}
		}

		// Nếu không phải hàng sale hoặc sale đã hết hạn, lấy giá thường
		if !isFlashSale {
			variant, err := uc.productRepo.GetVariantByID(ctx, item.ProductVariantID)
			if err != nil || variant == nil {
				continue // Bỏ qua sản phẩm lỗi
			}
			currentPrice = variant.SalePrice // Hoặc OriginalPrice tùy logic của bạn
		}

		// 3.2. Lấy thông tin chi tiết của sản phẩm để hiển thị
		variantInfo, _ := uc.productRepo.GetVariantByID(ctx, item.ProductVariantID)
		productInfo, _ := uc.productRepo.GetByID(variantInfo.ProductID)
		var primaryImage *string
		for _, img := range productInfo.Images {
			if img.IsPrimary {
				primaryImage = &img.ImageURL
				break
			}
		}

		// 3.3. Thêm vào danh sách item của view
		cartView.Items = append(cartView.Items, cart.CartItemView{
			ID:                 item.ID,
			ProductID:          productInfo.ID,
			ProductVariantID:   item.ProductVariantID,
			ProductName:        productInfo.Name,
			VariantSKU:         variantInfo.SKU,
			VariantImage:       primaryImage,
			Quantity:           item.Quantity,
			Price:              currentPrice,
			Subtotal:           currentPrice * float64(item.Quantity),
			IsFlashSale:        isFlashSale,
			FlashSaleProductID: item.FlashSaleProductID,
		})

		// 3.4. Cộng dồn vào tổng tiền
		cartView.TotalAmount += currentPrice * float64(item.Quantity)
	}

	return cartView, nil
}

// UpdateItemQuantity kiểm tra quyền sở hữu trước khi cập nhật.
func (uc *CartUsecase) UpdateItemQuantity(ctx context.Context, userID, cartItemID int64, quantity int) error {
	// 1. Lấy giỏ hàng của người dùng hiện tại
	userCart, err := uc.cartRepo.GetByUserID(userID)
	if err != nil {
		return err // Lỗi hoặc không tìm thấy giỏ hàng
	}

	// 2. Lấy item cần cập nhật
	itemToUpdate, err := uc.cartRepo.GetItemByID(cartItemID)
	if err != nil {
		return err // Lỗi hoặc không tìm thấy item
	}

	// 3. So sánh cart_id để xác thực quyền sở hữu
	if itemToUpdate.CartID != userCart.ID {
		return cart.ErrForbidden
	}

	// 4. Nếu hợp lệ, tiến hành cập nhật
	return uc.cartRepo.UpdateItemQuantityByID(cartItemID, quantity)
}

// RemoveItem gọi thẳng xuống repository vì logic kiểm tra quyền đã nằm trong câu SQL.
func (uc *CartUsecase) RemoveItem(ctx context.Context, userID, cartItemID int64) error {
	return uc.cartRepo.RemoveItem(userID, cartItemID)
}
