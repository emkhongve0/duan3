package usecase

import (
	"database/sql"
	"e-commerce-backend/config"           // Thêm import này
	"e-commerce-backend/internal/product" // <-- THÊM import này
	"e-commerce-backend/internal/user"
	"e-commerce-backend/pkg/utils"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockUserRepository là một mock cho tầng repository.
type mockUserRepository struct {
	mock.Mock
}

// Implement tất cả các phương thức của user.UserRepository interface
func (m *mockUserRepository) Create(u *user.User) error {
	args := m.Called(u)
	return args.Error(0)
}

func (m *mockUserRepository) GetByEmail(email string) (*user.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *mockUserRepository) GetByID(id int64) (*user.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *mockUserRepository) UpdateRefreshToken(userID int64, refreshToken string) error {
	args := m.Called(userID, refreshToken)
	return args.Error(0)
}

// SỬA LỖI Ở ĐÂY: Thay thế user.Product thành product.Product
func (m *mockUserRepository) GetViewedProducts(userID int64, limit int) ([]product.Product, error) {
	args := m.Called(userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]product.Product), args.Error(1)
}

// Implement các hàm mới cho logic khóa tài khoản
func (m *mockUserRepository) ResetFailedAttempts(userID int64) error {
	args := m.Called(userID)
	return args.Error(0)
}

func (m *mockUserRepository) HandleFailedLogin(u *user.User) error {
	args := m.Called(u)
	return args.Error(0)
}

func (m *mockUserRepository) DeleteVerificationToken(email string) error {
	args := m.Called(email)
	return args.Error(0)
}

func (m *mockUserRepository) SaveVerificationToken(email, token string) error {
	args := m.Called(email, token)
	return args.Error(0)
}

func (m *mockUserRepository) GetVerificationToken(email string) (string, error) {
	args := m.Called(email)
	return args.String(0), args.Error(1)
}

func (m *mockUserRepository) FindUserByVerificationToken(email, token string) (*user.User, error) {
	args := m.Called(email, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *mockUserRepository) SetEmailVerified(userID int64) error {
	args := m.Called(userID)
	return args.Error(0)
}

func (m *mockUserRepository) StoreVerificationToken(userID int64, email, token string, expiresAt time.Time) error {
	args := m.Called(userID, email, token, expiresAt)
	return args.Error(0)
}

// Mock cho email.Sender
type mockEmailSender struct {
	mock.Mock
}

func (m *mockEmailSender) Send(to, subject, body string) error {
	args := m.Called(to, subject, body)
	return args.Error(0)
}

// setupTest tạo một usecase với mock repository để kiểm thử.
func setupTest() (*UserUsecase, *mockUserRepository, *mockEmailSender) {
	mockRepo := new(mockUserRepository)
	mockSender := new(mockEmailSender)
	// Cấu hình một config giả để test
	cfg := config.Config{
		JWTAccessTokenSecret:     "test-access-secret",
		JWTRefreshTokenSecret:    "test-refresh-secret",
		JWTAccessTokenExpiresIn:  "15m",
		JWTRefreshTokenExpiresIn: "7d",
	}
	usecase := NewUserUsecase(mockRepo, cfg, mockSender)
	return usecase.(*UserUsecase), mockRepo, mockSender
}

func TestCreateUser(t *testing.T) {
	uc, mockRepo, mockSender := setupTest()

	t.Run("Thành công", func(t *testing.T) {
		mockRepo.On("Create", mock.AnythingOfType("*user.User")).Return(nil).Once()
		mockRepo.On("StoreVerificationToken", mock.AnythingOfType("int64"), mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("time.Time")).Return(nil).Maybe()
		mockSender.On("Send", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
		_, err := uc.Register("Test User", "test@example.com", "password123")
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
		mockSender.AssertExpectations(t)
	})

	t.Run("Email đã tồn tại", func(t *testing.T) {
		mockRepo.On("Create", mock.AnythingOfType("*user.User")).Return(errors.New("lỗi: users_email_key")).Once()
		_, err := uc.Register("Test User", "test@example.com", "password123")
		assert.Equal(t, user.ErrEmailExisted, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestLogin(t *testing.T) {
	uc, mockRepo, _ := setupTest()

	// Chuẩn bị một user hợp lệ trong mock
	hashedPassword, _ := utils.HashPassword("password123")
	mockUser := &user.User{
		ID:       1,
		Email:    "test@example.com",
		Password: hashedPassword,
		Role:     "customer",
	}

	t.Run("Đăng nhập thành công", func(t *testing.T) {
		// Arrange
		mockRepo.On("GetByEmail", "test@example.com").Return(mockUser, nil).Once()
		mockRepo.On("ResetFailedAttempts", mockUser.ID).Return(nil).Once()
		mockRepo.On("UpdateRefreshToken", mockUser.ID, mock.AnythingOfType("string")).Return(nil).Once()

		// Act
		accessToken, refreshToken, err := uc.Login("test@example.com", "password123")

		// Assert
		assert.NoError(t, err)
		assert.NotEmpty(t, accessToken)
		assert.NotEmpty(t, refreshToken)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Sai mật khẩu", func(t *testing.T) {
		// Arrange
		mockRepo.On("GetByEmail", "test@example.com").Return(mockUser, nil).Once()
		mockRepo.On("HandleFailedLogin", mockUser).Return(nil).Once() // Mong đợi hàm này được gọi

		// Act
		_, _, err := uc.Login("test@example.com", "wrongpassword")

		// Assert
		assert.Equal(t, user.ErrInvalidCredentials, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Tài khoản không tồn tại", func(t *testing.T) {
		// Arrange
		mockRepo.On("GetByEmail", "notfound@example.com").Return(nil, user.ErrUserNotFound).Once()

		// Act
		_, _, err := uc.Login("notfound@example.com", "password123")

		// Assert
		assert.Equal(t, user.ErrInvalidCredentials, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Tài khoản bị khóa", func(t *testing.T) {
		// Arrange
		lockedUser := *mockUser // Sao chép để không ảnh hưởng các test khác
		lockedUser.LockedUntil = sql.NullTime{
			Time:  time.Now().Add(15 * time.Minute),
			Valid: true,
		}
		mockRepo.On("GetByEmail", "locked@example.com").Return(&lockedUser, nil).Once()

		// Act
		_, _, err := uc.Login("locked@example.com", "password123")

		// Assert
		assert.Equal(t, user.ErrAccountLocked, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestGetUserByID(t *testing.T) {
	uc, mockRepo, _ := setupTest()
	mockUser := &user.User{ID: 1, Email: "test@example.com"}

	t.Run("Thành công", func(t *testing.T) {
		mockRepo.On("GetByID", int64(1)).Return(mockUser, nil).Once()
		u, err := uc.GetUserByID(1)
		assert.NoError(t, err)
		assert.Equal(t, mockUser.ID, u.ID)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Không tìm thấy", func(t *testing.T) {
		mockRepo.On("GetByID", int64(2)).Return(nil, errors.New("not found")).Once()
		_, err := uc.GetUserByID(2)
		assert.Error(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestGetViewedProducts(t *testing.T) {
	uc, mockRepo, _ := setupTest()
	userID := int64(1)
	mockProducts := []product.Product{
		{ID: 101, Name: "Sản phẩm đã xem 1"},
		{ID: 102, Name: "Sản phẩm đã xem 2"},
	}

	t.Run("Thành công", func(t *testing.T) {
		mockRepo.On("GetViewedProducts", userID, 20).Return(mockProducts, nil).Once()
		products, err := uc.GetViewedProducts(userID)
		assert.NoError(t, err)
		assert.Len(t, products, 2)
		assert.Equal(t, "Sản phẩm đã xem 1", products[0].Name)
		mockRepo.AssertExpectations(t)
	})
}

func TestLogout(t *testing.T) {
	uc, mockRepo, _ := setupTest()
	userID := int64(1)

	mockRepo.On("UpdateRefreshToken", userID, "").Return(nil).Once()
	err := uc.Logout(userID)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
