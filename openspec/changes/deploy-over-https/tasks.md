## 1. Chống dò mã và hết hạn (Go)

- [ ] 1.1 Thêm vào `room`: đếm lần sai theo IP và theo room, chặn IP sau 5 lần, đổi password sau 20 lần; kèm test
- [ ] 1.2 Thêm vào `room`: tìm và đóng room quá 10 phút chưa có máy vào; kèm test với đồng hồ giả
- [ ] 1.3 Viết package `ratelimit` đếm theo IP mỗi phút; kèm test
- [ ] 1.4 Nối vào `signaling`: IP thật từ `CLIENT_IP_HEADER`, giới hạn 30 lần mỗi phút, tối đa 1.000 kết nối, quét room hết hạn, các message mới; kèm test với kết nối thật
- [ ] 1.5 Đọc `PORT`, thêm header `Strict-Transport-Security`

## 2. Giao diện (TypeScript)

- [ ] 2.1 Thêm message mới vào `signaling.ts` và `session.ts`
- [ ] 2.2 Hiện mã hết hạn, password đã đổi, bị chặn và vượt giới hạn, mỗi lỗi kèm cách xử lý
- [ ] 2.3 Viết module Wake Lock kèm test, nối vào trạng thái kết nối, nhắc người dùng khi không giữ được màn hình

## 3. Đóng gói

- [ ] 3.1 Viết `Dockerfile` và `.dockerignore`; build và chạy thử image trên MacBook
- [ ] 3.2 Viết `render.yaml`: Docker, Singapore, gói miễn phí, `CLIENT_IP_HEADER`
- [ ] 3.3 Cập nhật `README.md`, `docs/Plan` và `CLAUDE.md`: Render thay Caddy và Docker Compose, chống dò mã chuyển lên bước 2

## 4. Kiểm tra trước khi deploy

- [ ] 4.1 Chạy test Go, test frontend, kiểm tra type và build; ghi lại kết quả
- [ ] 4.2 Thử trong trình duyệt với image Docker: ghép, gửi file, nhập sai 5 lần, password đổi
- [ ] 4.3 Commit; chỉ push khi PO đồng ý

## 5. Deploy và thử thật

- [ ] 5.1 PO tạo service trên Render từ repo GitHub
- [ ] 5.2 Kiểm tra bản deploy: HTTPS, chuyển từ HTTP, WebSocket, và `CLIENT_IP_HEADER` không giả được
- [ ] 5.3 PO thử MacBook với iPhone qua địa chỉ Render: gửi hai chiều với file giả, ghi lại hộp hỏi quyền nếu có
- [ ] 5.4 PO để iPhone yên quá thời gian tự khóa trong lúc kết nối, màn hình vẫn sáng
