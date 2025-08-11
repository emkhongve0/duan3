package cart

import (
	"context"
)

// CartRepository định nghĩa interface cho CSDL.
type CartRepository interface {
	GetByUserID(userID int64) (*Cart, error)
	Create(userID int64) (*Cart, error)
	AddItem(item *CartItem) error
	UpdateItemQuantity(cartID, variantID int64, quantity int) error
	GetItemByCartAndVariant(cartID, variantID int64) (*CartItem, error)
	ClearCart(cartID int64) error
}

// CartUsecaseInterface định nghĩa interface cho logic nghiệp vụ.
type CartUsecaseInterface interface {
	AddToCart(userID int64, req AddToCartRequest) (*Cart, error)
	GetCart(userID int64) (*Cart, error)
}

type Usecase interface {
	AddToCart(ctx context.Context, userID int64, req AddToCartRequest) error
	GetCartView(ctx context.Context, userID int64) (*CartView, error)
	UpdateItemQuantity(ctx context.Context, userID, cartItemID int64, quantity int) error
	RemoveItem(ctx context.Context, userID, cartItemID int64) error
}

type Repository interface {
	Create(userID int64) (*Cart, error)
	GetByUserID(userID int64) (*Cart, error)
	GetItemByCartAndVariant(cartID, variantID int64) (*CartItem, error)
	AddItem(item *CartItem) error
	GetItemByID(cartItemID int64) (*CartItem, error)
	UpdateItemQuantityByID(cartItemID int64, quantity int) error
	RemoveItem(userID, cartItemID int64) error
	ClearCart(cartID int64) error
}
