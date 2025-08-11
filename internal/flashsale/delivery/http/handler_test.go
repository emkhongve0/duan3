package http

import (
	"bytes"
	"context"
	"e-commerce-backend/internal/flashsale"
	"e-commerce-backend/internal/user"
	"e-commerce-backend/pkg/common"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock Usecase ---
type mockFlashSaleUsecase struct{ mock.Mock }

func (m *mockFlashSaleUsecase) Create(ctx context.Context, req flashsale.CreateFlashSaleRequest) (*flashsale.FlashSale, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flashsale.FlashSale), args.Error(1)
}
func (m *mockFlashSaleUsecase) AddProduct(ctx context.Context, fsID int64, req flashsale.AddProductRequest) (*flashsale.FlashSaleProduct, error) {
	args := m.Called(ctx, fsID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flashsale.FlashSaleProduct), args.Error(1)
}
func (m *mockFlashSaleUsecase) GetActive(ctx context.Context) ([]flashsale.FlashSaleView, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]flashsale.FlashSaleView), args.Error(1)
}

// --- Test Cases ---

func TestFlashSaleHandler_GetActive(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Lấy danh sách sale hoạt động thành công", func(t *testing.T) {
		// Arrange
		mockUsecase := new(mockFlashSaleUsecase)
		handler := NewFlashSaleHandler(mockUsecase)

		mockView := []flashsale.FlashSaleView{{ID: 1, Name: "Big Sale"}}
		mockUsecase.On("GetActive", mock.Anything).Return(mockView, nil).Once()

		rr := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rr)
		c.Request, _ = http.NewRequest(http.MethodGet, "/flash-sales", nil)

		// Act
		handler.GetActive(c)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		var resBody []flashsale.FlashSaleView
		json.Unmarshal(rr.Body.Bytes(), &resBody)
		assert.Len(t, resBody, 1)
		assert.Equal(t, "Big Sale", resBody[0].Name)
		mockUsecase.AssertExpectations(t)
	})
}

func TestFlashSaleHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Tạo flash sale thành công (Admin)", func(t *testing.T) {
		// Arrange
		mockUsecase := new(mockFlashSaleUsecase)
		handler := NewFlashSaleHandler(mockUsecase)

		req := flashsale.CreateFlashSaleRequest{
			Name:      "Super Sale",
			StartTime: time.Now(),
			EndTime:   time.Now().Add(24 * time.Hour),
		}
		mockRes := &flashsale.FlashSale{ID: 1, Name: req.Name}

		// === PHẦN SỬA LỖI: Sử dụng mock.MatchedBy để so sánh linh hoạt ===
		mockUsecase.On("Create",
			mock.Anything, // Đối số context có thể là bất kỳ context nào
			// Chỉ so sánh các trường quan trọng, bỏ qua vấn đề của time.Time
			mock.MatchedBy(func(r flashsale.CreateFlashSaleRequest) bool {
				return r.Name == req.Name
			}),
		).Return(mockRes, nil).Once()

		rr := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rr)

		reqBody, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest(http.MethodPost, "/flash-sales", bytes.NewBuffer(reqBody))

		claims := &user.Claims{UserID: 1, Role: "admin"}
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), common.ClaimsContextKey, claims))

		// Act
		handler.Create(c)

		// Assert
		assert.Equal(t, http.StatusCreated, rr.Code)
		mockUsecase.AssertExpectations(t)
	})
}
