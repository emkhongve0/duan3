package http

import (
	"e-commerce-backend/internal/flashsale"
	"e-commerce-backend/pkg/apperror"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// FlashSaleHandler xử lý các request HTTP liên quan đến chức năng Flash Sale.
type FlashSaleHandler struct {
	uc flashsale.Usecase
}

// NewFlashSaleHandler tạo một instance mới của FlashSaleHandler.
func NewFlashSaleHandler(uc flashsale.Usecase) *FlashSaleHandler {
	return &FlashSaleHandler{uc: uc}
}

// =================================================================================
// Handlers dành cho Client (Công khai)
// =================================================================================

// GetActive godoc
// @Summary      (Client) Lấy các chương trình Flash Sale đang diễn ra
// @Description  Lấy danh sách chi tiết các chương trình Flash Sale đang trong thời gian hoạt động, bao gồm cả các sản phẩm được giảm giá.
// @Tags         Flash Sales (Client)
// @Produce      json
// @Success      200 {array} flashsale.FlashSaleView "Danh sách các chương trình flash sale đang hoạt động"
// @Failure      500 {object} apperror.AppError "Lỗi hệ thống"
// @Router       /flash-sales [get]
func (h *FlashSaleHandler) GetActive(c *gin.Context) {
	// Gọi đến usecase để lấy dữ liệu
	sales, err := h.uc.GetActive(c.Request.Context())
	if err != nil {
		// Nếu có lỗi, chuyển cho middleware ErrorHandler xử lý
		c.Error(err)
		return
	}

	// Nếu không có chương trình nào, trả về một mảng rỗng thay vì null
	if sales == nil {
		c.JSON(http.StatusOK, []flashsale.FlashSaleView{})
		return
	}

	// Trả về dữ liệu thành công
	c.JSON(http.StatusOK, sales)
}

// =================================================================================
// Handlers dành cho Admin (Yêu cầu xác thực và quyền Admin)
// =================================================================================

// Create godoc
// @Summary      (Admin) Tạo chương trình Flash Sale
// @Description  Tạo một chương trình Flash Sale mới với tên và thời gian bắt đầu/kết thúc.
// @Tags         Flash Sales (Admin)
// @Accept       json
// @Produce      json
// @Param        flash_sale body flashsale.CreateFlashSaleRequest true "Thông tin chi tiết của chương trình Flash Sale"
// @Success      201 {object} flashsale.FlashSale "Chương trình Flash Sale vừa được tạo"
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      403 {object} apperror.AppError "Không có quyền Admin"
// @Router       /flash-sales [post]
func (h *FlashSaleHandler) Create(c *gin.Context) {
	// 1. Bind và validate dữ liệu JSON từ body của request
	var req flashsale.CreateFlashSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Nếu dữ liệu không hợp lệ, trả về lỗi Bad Request
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	// 2. Gọi usecase để thực hiện logic tạo mới
	fs, err := h.uc.Create(c.Request.Context(), req)
	if err != nil {
		c.Error(err)
		return
	}

	// 3. Trả về response thành công với status 201 Created
	c.JSON(http.StatusCreated, fs)
}

// AddProduct godoc
// @Summary      (Admin) Thêm sản phẩm vào chương trình Flash Sale
// @Description  Thêm một biến thể sản phẩm (variant) vào một chương trình Flash Sale đã có với giá và số lượng ưu đãi.
// @Tags         Flash Sales (Admin)
// @Accept       json
// @Produce      json
// @Param        id path int true "ID của chương trình Flash Sale"
// @Param        product body flashsale.AddProductRequest true "Thông tin sản phẩm được thêm vào"
// @Success      201 {object} flashsale.FlashSaleProduct "Sản phẩm vừa được thêm vào chương trình"
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      404 {object} apperror.AppError "Không tìm thấy chương trình Flash Sale hoặc biến thể sản phẩm"
// @Failure      409 {object} apperror.AppError "Sản phẩm này đã có trong chương trình"
// @Router       /flash-sales/{id}/products [post]
func (h *FlashSaleHandler) AddProduct(c *gin.Context) {
	// 1. Lấy ID của chương trình Flash Sale từ URL
	fsID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	// 2. Bind và validate dữ liệu sản phẩm từ body
	var req flashsale.AddProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	// 3. Gọi usecase để thêm sản phẩm
	fsp, err := h.uc.AddProduct(c.Request.Context(), fsID, req)
	if err != nil {
		c.Error(err)
		return
	}

	// 4. Trả về response thành công
	c.JSON(http.StatusCreated, fsp)
}
