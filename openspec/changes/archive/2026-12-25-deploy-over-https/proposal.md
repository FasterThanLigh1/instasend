## Why

Bản đầu chỉ chạy qua HTTP từ MacBook, nên password đi dạng rõ và iPhone không giữ được màn hình sáng. Đưa server lên Render cho HTTPS mà không cần tên miền. Vì trang sẽ mở ra Internet, chống dò mã phải có cùng lúc, không đợi tới bước 4.

## What Changes

- Chạy server Go hiện tại trên Render bản miễn phí, khu vực Singapore, bằng một `Dockerfile`. File vẫn đi thẳng giữa hai máy.
- Chống dò mã: một IP nhập sai 5 lần ở một room thì bị chặn khỏi room đó. Room bị sai 20 lần từ mọi nơi thì đổi password.
- Giới hạn theo IP cho tạo room và nhập mã, và giới hạn tổng số kết nối của server.
- Mã hết hạn sau 10 phút nếu chưa có máy nào vào.
- Giữ màn hình sáng khi hai máy đang kết nối.

**Chưa làm ở bước này:** vào lại room sau khi mất mạng, QR, chọn nhiều file một lần, khác subnet, VPN, 4G, tên miền riêng.

## Capabilities

### New Capabilities

- `public-hosting`: truy cập app qua HTTPS trên Internet và không để lộ mã.

### Modified Capabilities

- `device-pairing`: thêm chống dò mã, giới hạn theo IP và mã hết hạn.
- `file-transfer`: thêm giữ màn hình sáng khi đang kết nối.

## Impact

- `server/`: cổng và header IP lấy từ biến môi trường, thêm giới hạn và dọn room hết hạn.
- `web/`: Wake Lock, thông báo mã hết hạn và password đã đổi.
- File mới: `Dockerfile`, `.dockerignore`, `render.yaml`. Không thêm thư viện.
- `docs/Plan`, `CLAUDE.md`, `README.md`: bỏ Caddy và Docker Compose, ghi cách deploy.
- Bên ngoài: tài khoản Render và repo GitHub của PO. Render đứng giữa phần signaling, nên về lý thuyết phải tin Render; nội dung file không đi qua đó.
