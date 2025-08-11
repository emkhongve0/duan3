package http

import (
	"e-commerce-backend/config"
	platformjwt "e-commerce-backend/internal/platform/jwt"
	"e-commerce-backend/internal/product"
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/common"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productUsecase product.ProductUsecaseInterface
}

func NewProductHandler(uc product.ProductUsecaseInterface) *ProductHandler {
	return &ProductHandler{productUsecase: uc}
}

func AuthMiddleware(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		if len(tokenString) < 7 || tokenString[:7] != "Bearer " {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
			return
		}
		tokenString = tokenString[7:]

		// SỬA ĐỔI Ở ĐÂY: Dùng platformjwt.ValidateToken
		claims, err := platformjwt.ValidateToken(tokenString, cfg.JWTAccessTokenSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token", "details": err.Error()})
			return
		}

		var userID int64
		if userIDFloat, ok := claims["user_id"].(float64); ok {
			userID = int64(userIDFloat)
		} else if userIDInt, ok := claims["user_id"].(int64); ok {
			userID = userIDInt
		} else {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "User ID not found in token or invalid type, expected float64 or int64"})
			return
		}

		c.Set(string(common.ClaimsContextKey), map[string]interface{}{"user_id": userID})
		c.Next()
	}
}

// mapProductToResponse chuyển đổi từ entity sang DTO, bao gồm cả tính toán.
func mapProductToResponse(p *product.Product) product.ProductResponse {
	var variantsRes []product.VariantResponse
	for _, v := range p.Variants {
		var discountPercentage int
		if v.OriginalPrice > 0 && v.SalePrice < v.OriginalPrice {
			discount := v.OriginalPrice - v.SalePrice
			discountPercentage = int(math.Round((discount / v.OriginalPrice) * 100))
		}
		variantsRes = append(variantsRes, product.VariantResponse{
			ID:                 v.ID,
			SKU:                v.SKU,
			Color:              v.Color,
			Size:               v.Size,
			OriginalPrice:      v.OriginalPrice,
			SalePrice:          v.SalePrice,
			DiscountPercentage: discountPercentage,
		})
	}

	var imagesRes []product.ImageResponse
	for _, i := range p.Images {
		imagesRes = append(imagesRes, product.ImageResponse{
			ImageURL:  i.ImageURL,
			IsPrimary: i.IsPrimary,
		})
	}

	return product.ProductResponse{
		ID:                p.ID,
		Name:              p.Name,
		Description:       p.Description,
		Material:          p.Material,
		UsageInstructions: p.UsageInstructions,
		Variants:          variantsRes,
		Images:            imagesRes,
	}
}

// CreateProduct godoc
// @Summary      Tạo sản phẩm mới (yêu cầu quyền Admin)
// @Description  Tạo một sản phẩm mới với các biến thể và hình ảnh chi tiết.
// @Tags         Products
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        product body product.CreateProductRequest true "Thông tin sản phẩm, biến thể và hình ảnh"
// @Success      201 {object} product.ProductResponse
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      401 {object} apperror.AppError "Chưa xác thực hoặc không có quyền"
// @Router       /products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	claimsVal, exists := c.Get(string(common.ClaimsContextKey))
	if !exists {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "User claims not found"})
		return
	}

	claims, ok := claimsVal.(map[string]interface{})
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid claims type"})
		return
	}
	var userID int64
	if userIDFloat, ok := claims["user_id"].(float64); ok {
		userID = int64(userIDFloat)
	} else if userIDInt, ok := claims["user_id"].(int64); ok {
		userID = userIDInt
	} else {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "User ID in claims is not valid"})
		return
	}

	var req product.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	req.SellerID = userID

	newProduct, err := h.productUsecase.CreateProduct(req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, newProduct)
}

// GetProductDetails godoc
// @Summary      Lấy chi tiết sản phẩm
// @Description  Lấy thông tin chi tiết của một sản phẩm bằng ID, bao gồm tất cả biến thể và hình ảnh.
// @Tags         Products
// @Produce      json
// @Param        id   path      int  true  "ID Sản phẩm"
// @Success      200  {object}  product.ProductResponse
// @Failure      404  {object}  apperror.AppError "Không tìm thấy sản phẩm"
// @Router       /products/{id} [get]
func (h *ProductHandler) GetProductDetails(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	p, err := h.productUsecase.GetProductDetails(c.Request.Context(), productID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, mapProductToResponse(p))
}

// (Các handler khác sẽ được cập nhật tương tự)
// Ví dụ chú thích cho các hàm còn lại:

// ListProducts godoc
// @Summary      Lấy danh sách sản phẩm
// @Description  Lấy danh sách sản phẩm với phân trang.
// @Tags         Products
// @Produce      json
// @Param        limit   query     int  false  "Số lượng sản phẩm mỗi trang" default(10)
// @Param        offset  query     int  false  "Vị trí bắt đầu lấy sản phẩm" default(0)
// @Success      200 {array} product.ProductResponse
// @Router       /products [get]
func (h *ProductHandler) ListProducts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	products, err := h.productUsecase.ListProducts(c.Request.Context(), limit, offset)
	if err != nil {
		c.Error(err)
		return
	}

	var res []product.ProductResponse
	for _, p := range products {
		res = append(res, mapProductToResponse(&p))
	}

	c.JSON(http.StatusOK, res)
}

// UpdateProduct godoc
// @Summary      Cập nhật sản phẩm (yêu cầu quyền Admin)
// @Description  Cập nhật thông tin của một sản phẩm.
// @Tags         Products
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "ID Sản phẩm"
// @Param        product body product.CreateProductRequest true "Thông tin cập nhật"
// @Success      200 {object} product.ProductResponse
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      401 {object} apperror.AppError "Chưa xác thực hoặc không có quyền"
// @Failure      404 {object} apperror.AppError "Không tìm thấy sản phẩm"
// @Router       /products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	var req product.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	updatedProduct, err := h.productUsecase.UpdateProduct(c.Request.Context(), productID, req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, mapProductToResponse(updatedProduct))
}

// DeleteProduct godoc
// @Summary      Xóa sản phẩm (yêu cầu quyền Admin)
// @Description  Xóa một sản phẩm khỏi hệ thống.
// @Tags         Products
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID Sản phẩm"
// @Success      200 {object} map[string]string
// @Failure      401 {object} apperror.AppError "Chưa xác thực hoặc không có quyền"
// @Failure      404 {object} apperror.AppError "Không tìm thấy sản phẩm"
// @Router       /products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	if err := h.productUsecase.DeleteProduct(c.Request.Context(), productID); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Xóa sản phẩm thành công."})
}

// ListNewArrivals godoc
// @Summary      Lấy danh sách sản phẩm mới nhất
// @Description  Lấy danh sách 8 sản phẩm được tạo gần đây nhất.
// @Tags         Products
// @Produce      json
// @Success      200 {array} product.ProductResponse
// @Router       /products/new-arrivals [get]
// ListNewArrivals godoc
// @Summary      Lấy danh sách sản phẩm mới nhất
// @Description  Lấy danh sách 8 sản phẩm được tạo gần đây nhất.
// @Tags         Products
// @Produce      json
// @Success      200 {array} product.ProductResponse
// @Router       /products/new-arrivals [get]
func (h *ProductHandler) ListNewArrivals(c *gin.Context) {
	// Giới hạn cố định là 8 sản phẩm mới nhất
	const limit = 8
	const offset = 0

	products, err := h.productUsecase.ListProducts(c.Request.Context(), limit, offset)
	if err != nil {
		c.Error(apperror.ErrInternal(err))
		return
	}

	// Map sang DTO và trả về
	var res []product.ProductResponse
	for _, p := range products {
		res = append(res, mapProductToResponse(&p))
	}
	c.JSON(http.StatusOK, res)
}

// GetSuggestedProducts godoc
// @Summary      Lấy danh sách sản phẩm gợi ý
// @Description  Lấy các sản phẩm liên quan (cùng danh mục) với sản phẩm hiện tại.
// @Tags         Products
// @Produce      json
// @Param        id   path      int  true  "ID Sản phẩm đang xem"
// @Success      200 {array} product.ProductResponse
// @Router       /products/{id}/suggestions [get]
func (h *ProductHandler) GetSuggestedProducts(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	products, err := h.productUsecase.GetSuggestedProducts(productID)
	if err != nil {
		c.Error(err)
		return
	}

	// (Map sang DTO để trả về)
	var res []product.ProductResponse
	for _, p := range products {
		// Lưu ý: response sẽ chỉ có thông tin cơ bản vì repository chỉ query vậy
		res = append(res, mapProductToResponse(&p))
	}
	c.JSON(http.StatusOK, res)
}

// RecordView godoc
// @Summary      Ghi lại lượt xem sản phẩm
// @Description  Được gọi khi người dùng xem chi tiết một sản phẩm.
// @Tags         Products
// @Security     BearerAuth
// @Param        id   path      int  true  "ID Sản phẩm"
// @Success      204  "No Content"
// @Router       /products/{id}/view [post]
// RecordView godoc
// @Summary      Ghi lại lượt xem sản phẩm
// @Description  Được gọi khi người dùng xem chi tiết một sản phẩm.
// @Tags         Products
// @Security     BearerAuth
// @Param        id   path      int  true  "ID Sản phẩm"
// @Success      204  "No Content"
// @Router       /products/{id}/view [post]
// RecordView godoc
func (h *ProductHandler) RecordView(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	claimsVal, exists := c.Get(string(common.ClaimsContextKey))
	if !exists {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": "Bạn chưa đăng nhập hoặc phiên đăng nhập không hợp lệ.",
		})
		return
	}

	claims, ok := claimsVal.(map[string]interface{})
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Kiểu dữ liệu xác thực không hợp lệ"})
		return
	}

	// Bạn đã lấy userID ra ở đây một cách chính xác
	var userID int64
	if userIDFloat, ok := claims["user_id"].(float64); ok {
		userID = int64(userIDFloat)
	} else if userIDInt, ok := claims["user_id"].(int64); ok {
		userID = userIDInt
	} else {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": "Không thể xác định ID người dùng từ thông tin xác thực.",
		})
		return
	}

	// === PHẦN SỬA LỖI: Sử dụng biến "userID" đã có ===
	if err := h.productUsecase.RecordProductView(c.Request.Context(), userID, productID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
