-- Tạo bảng chính để lưu yêu cầu trả hàng
CREATE TABLE return_requests (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    reason TEXT NOT NULL, -- Lý do trả hàng do người dùng nhập
    status VARCHAR(50) NOT NULL DEFAULT 'pending', -- Trạng thái: pending, approved, rejected, processing, completed
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_return_order
        FOREIGN KEY(order_id)
        REFERENCES orders(id)
        ON DELETE CASCADE,
    CONSTRAINT fk_return_user
        FOREIGN KEY(user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

-- Tạo bảng để lưu các sản phẩm được yêu cầu trả lại trong một request
CREATE TABLE return_request_items (
    id BIGSERIAL PRIMARY KEY,
    return_request_id BIGINT NOT NULL,
    order_item_id BIGINT NOT NULL, -- Tham chiếu đến sản phẩm cụ thể trong đơn hàng gốc
    quantity INT NOT NULL,
    CONSTRAINT fk_return_request
        FOREIGN KEY(return_request_id)
        REFERENCES return_requests(id)
        ON DELETE CASCADE
);

-- Tạo bảng để lưu các hình ảnh bằng chứng do người dùng gửi lên
CREATE TABLE return_request_images (
    id BIGSERIAL PRIMARY KEY,
    return_request_id BIGINT NOT NULL,
    image_url VARCHAR(255) NOT NULL,
    CONSTRAINT fk_return_request
        FOREIGN KEY(return_request_id)
        REFERENCES return_requests(id)
        ON DELETE CASCADE
);