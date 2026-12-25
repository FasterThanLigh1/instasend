## Why

Khi hai người đứng cạnh nhau, gõ 6 số và 6 ký tự trên điện thoại vừa chậm vừa dễ sai. Quét QR bằng app Camera có sẵn sẽ mở trang và nhập mã giúp họ.

## What Changes

- Màn hình mã hiện thêm một mã QR, ngay dưới ID và password.
- Máy B quét bằng app Camera của điện thoại. Trang mở ra, tự gửi yêu cầu kết nối và chờ máy A, không phải gõ hay bấm gì thêm.
- Máy A vẫn phải bấm Chấp nhận như hiện tại.
- Nếu mã đã hết hạn hoặc bị đổi, máy B thấy lỗi ở form nhập mã, với ID và password từ QR đã điền sẵn.
- Password được xóa khỏi thanh địa chỉ ngay khi trang mở.

**Chưa làm ở bước này:** quét QR ngay trong trang (cần xin quyền camera), nút sao chép hoặc chia sẻ link, tiếng Anh.

## Capabilities

### New Capabilities

Không có.

### Modified Capabilities

- `device-pairing`: thêm cách vào room bằng mã QR.

## Impact

- `web/`: hiện QR, đọc mã từ địa chỉ trang. Thêm thư viện `uqr` để tạo QR.
- `server/`: không đổi. Mọi giới hạn và kiểm tra hiện có vẫn áp dụng cho máy quét QR.
- `PRODUCT.md`: chuyển QR sang phần đã có.
