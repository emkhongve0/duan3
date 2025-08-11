package http

import (
	"bytes"
	"context"
	"e-commerce-backend/internal/order"
	"e-commerce-backend/internal/user"
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/common"
	"encoding/json"
	"io" // Sử dụng cho các phiên bản Go < 1.16
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock cho OrderUsecaseInterface ---
type mockOrderUsecase struct {
	mock.Mock
}

func (m *mockOrderUsecase) CreateOrderFromCart(ctx context.Context, userID int64, req order.CreateOrderRequest) (*order.Order, error) {
	args := m.Called(ctx, userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*order.Order), args.Error(1)
}

func (m *mockOrderUsecase) ListUserOrders(ctx context.Context, userID int64, filter order.ListUserOrdersFilter) ([]order.Order, error) {
	args := m.Called(ctx, userID, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]order.Order), args.Error(1)
}

func (m *mockOrderUsecase) TrackOrderPublic(ctx context.Context, req order.TrackOrderRequest) (*order.OrderPublicView, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*order.OrderPublicView), args.Error(1)
}

func (m *mockOrderUsecase) CancelOrder(ctx context.Context, userID, orderID int64, reason string) error {
	args := m.Called(ctx, userID, orderID, reason)
	return args.Error(0)
}

func (m *mockOrderUsecase) RepeatOrder(ctx context.Context, userID, orderID int64) error {
	args := m.Called(ctx, userID, orderID)
	return args.Error(0)
}

func (m *mockOrderUsecase) CreateReturnRequest(ctx context.Context, userID, orderID int64, req order.CreateReturnRequest) (*order.ReturnRequest, error) {
	args := m.Called(ctx, userID, orderID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*order.ReturnRequest), args.Error(1)
}

func (m *mockOrderUsecase) RequestTrackingOTP(ctx context.Context, req order.TrackOrderRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *mockOrderUsecase) GenerateInvoice(ctx context.Context, userID, orderID int64) (*gofpdf.Fpdf, error) {
	args := m.Called(ctx, userID, orderID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*gofpdf.Fpdf), args.Error(1)
}

// --- Helper tạo context test ---
func setupTestContext(recorder *httptest.ResponseRecorder, userID *int64) *gin.Context {
	c, _ := gin.CreateTestContext(recorder)
	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	ctx := req.Context()

	if userID != nil {
		claims := &user.Claims{UserID: *userID}
		ctx = context.WithValue(ctx, common.ClaimsContextKey, claims)
	}

	c.Request = req.WithContext(ctx)
	return c
}

// --- Test Cases ---

func TestOrderHandler_CreateOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := int64(1)

	t.Run("Thành công - Tạo đơn hàng", func(t *testing.T) {
		mockUsecase := new(mockOrderUsecase)
		handler := NewOrderHandler(mockUsecase)

		reqBody := order.CreateOrderRequest{
			ShippingAddress: "123 Main St",
			ConfirmEmail:    "",
		}
		mockOrderResult := &order.Order{ID: 101, UserID: userID, TotalAmount: 500}
		mockUsecase.On("CreateOrderFromCart", mock.Anything, userID, reqBody).Return(mockOrderResult, nil).Once()

		recorder := httptest.NewRecorder()
		c := setupTestContext(recorder, &userID)

		jsonBody, _ := json.Marshal(reqBody)
		c.Request.Method = http.MethodPost
		c.Request.Body = io.NopCloser(bytes.NewBuffer(jsonBody))

		handler.CreateOrder(c)

		assert.Equal(t, http.StatusCreated, recorder.Code)
		var result order.Order
		json.Unmarshal(recorder.Body.Bytes(), &result)
		assert.Equal(t, mockOrderResult.ID, result.ID)
		mockUsecase.AssertExpectations(t)
	})

	t.Run("Thành công - Kích hoạt Honeypot", func(t *testing.T) {
		mockUsecase := new(mockOrderUsecase)
		handler := NewOrderHandler(mockUsecase)

		reqBody := order.CreateOrderRequest{
			ShippingAddress: "123 Main St",
			ConfirmEmail:    "im-a-bot@bot.com",
		}

		recorder := httptest.NewRecorder()
		c := setupTestContext(recorder, &userID)

		jsonBody, _ := json.Marshal(reqBody)
		c.Request.Method = http.MethodPost
		c.Request.Body = io.NopCloser(bytes.NewBuffer(jsonBody))

		handler.CreateOrder(c)

		assert.Equal(t, http.StatusCreated, recorder.Code)
		mockUsecase.AssertNotCalled(t, "CreateOrderFromCart")
	})

	t.Run("Thất bại - Chưa xác thực", func(t *testing.T) {
		mockUsecase := new(mockOrderUsecase)
		handler := NewOrderHandler(mockUsecase)

		recorder := httptest.NewRecorder()
		c := setupTestContext(recorder, nil)

		handler.CreateOrder(c)

		// handler của bạn sẽ gọi c.Error, middleware lỗi sẽ xử lý và set status
		// Để test đơn giản, ta chỉ cần kiểm tra usecase không được gọi
		// Trong một bài test tích hợp, bạn sẽ kiểm tra recorder.Code
		mockUsecase.AssertNotCalled(t, "CreateOrderFromCart")
	})
}

func TestOrderHandler_ListOrders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := int64(1)

	t.Run("Thành công - Lấy danh sách không có filter", func(t *testing.T) {
		mockUsecase := new(mockOrderUsecase)
		handler := NewOrderHandler(mockUsecase)

		mockOrders := []order.Order{
			{ID: 1, UserID: userID, TotalAmount: 100, Status: "completed"},
			{ID: 2, UserID: userID, TotalAmount: 200, Status: "pending_confirmation"},
		}

		mockUsecase.On("ListUserOrders", mock.Anything, userID, order.ListUserOrdersFilter{}).Return(mockOrders, nil).Once()

		recorder := httptest.NewRecorder()
		c := setupTestContext(recorder, &userID)
		c.Request.URL.RawQuery = ""

		handler.ListOrders(c)

		assert.Equal(t, http.StatusOK, recorder.Code)
		var result []order.OrderResponse
		json.Unmarshal(recorder.Body.Bytes(), &result)
		assert.Len(t, result, 2)
		assert.Equal(t, mockOrders[0].ID, result[0].ID)
		mockUsecase.AssertExpectations(t)
	})
}

func TestOrderHandler_CancelOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := int64(1)
	orderID := int64(101)
	reason := "Changed my mind"

	t.Run("Thành công - Hủy đơn hàng", func(t *testing.T) {
		mockUsecase := new(mockOrderUsecase)
		handler := NewOrderHandler(mockUsecase)

		mockUsecase.On("CancelOrder", mock.Anything, userID, orderID, reason).Return(nil).Once()

		recorder := httptest.NewRecorder()
		c := setupTestContext(recorder, &userID)
		c.Params = gin.Params{{Key: "id", Value: "101"}}

		reqBody := order.CancelOrderRequest{Reason: reason}
		jsonBody, _ := json.Marshal(reqBody)
		c.Request.Method = http.MethodPatch
		c.Request.Body = io.NopCloser(bytes.NewBuffer(jsonBody))

		handler.CancelOrder(c)

		assert.Equal(t, http.StatusNoContent, recorder.Code)
		mockUsecase.AssertExpectations(t)
	})

	t.Run("Thất bại - Không tìm thấy đơn hàng", func(t *testing.T) {
		mockUsecase := new(mockOrderUsecase)
		handler := NewOrderHandler(mockUsecase)

		// SỬA LỖI: Tạo lỗi not found bằng hàm NewError
		errNotFound := apperror.NewError(http.StatusNotFound, "order not found", nil)
		mockUsecase.On("CancelOrder", mock.Anything, userID, orderID, reason).Return(errNotFound).Once()

		recorder := httptest.NewRecorder()
		c := setupTestContext(recorder, &userID)

		// Giả lập middleware lỗi sẽ xử lý apperror và set response
		// Ta cần thêm Error middleware vào router test để có kết quả chính xác
		// Tuy nhiên, để đơn giản, ta chỉ gọi handler và kiểm tra nó có gọi c.Error không
		c.Request.Header.Set("Content-Type", "application/json") // Cần thiết cho c.Error

		c.Params = gin.Params{{Key: "id", Value: "101"}}

		reqBody := order.CancelOrderRequest{Reason: reason}
		jsonBody, _ := json.Marshal(reqBody)
		c.Request.Method = http.MethodPatch
		c.Request.Body = io.NopCloser(bytes.NewBuffer(jsonBody))

		handler.CancelOrder(c)

		// Kiểm tra rằng handler đã đẩy đúng lỗi vào context
		assert.Equal(t, errNotFound, c.Errors.Last().Err)
		mockUsecase.AssertExpectations(t)
	})
}
