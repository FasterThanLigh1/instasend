## 1. Khởi tạo

- [x] 1.1 Tạo Go module trong `/server` và project Vue 3, TypeScript, Vite, Vitest trong `/web`; Vite build vào `server/webui/dist`
- [x] 1.2 Thêm `.gitignore` cho `node_modules` và bản build, giữ `.gitkeep` để Go biên dịch được từ repo mới clone
- [x] 1.3 Phục vụ frontend bằng `go:embed` kèm header CSP, nghe cổng 8080 và in ra các địa chỉ IP nội bộ để mở trên iPhone

## 2. Room và signaling (Go)

- [x] 2.1 Viết package `room`: tạo room, vào room, chấp nhận, từ chối, rời room; kèm test cho sai mã, room đã đầy và ID không trùng
- [x] 2.2 Viết package `signaling`: kiểm tra message, chuyển giữa WebSocket và `room`, chỉ chuyển `signal` sau khi chấp nhận
- [x] 2.3 Test signaling bằng hai kết nối thật trong test: ghép thành công, message sai chỉ ảnh hưởng client gửi nó, một máy rời đi thì máy kia được báo
- [x] 2.4 Chạy `go vet` và `go test -race ./...`

## 3. Kết nối (TypeScript)

- [x] 3.1 Viết `signaling.ts` với type khớp struct Go
- [x] 3.2 Viết `peer.ts`: offer, answer, ICE candidate, hai DataChannel, hết 15 giây thì báo lỗi, báo khi mất kết nối

## 4. Truyền file (TypeScript)

- [x] 4.1 Viết bên gửi: đề nghị, chunk 64 KB, backpressure, dừng khi kênh đóng hoặc không đọc được file; kèm test với kênh giả
- [x] 4.2 Viết bên nhận: giới hạn 100 MB tính cả file chưa lưu, từ chối, thừa byte, file rỗng, đứt giữa chừng; kèm test
- [x] 4.3 Test bên gửi nối với bên nhận: nội dung nhận được giống hệt file gốc

## 5. Giao diện

- [x] 5.1 Màn hình ghép: ID, password, ô nhập mã, chờ chấp nhận, chấp nhận hoặc từ chối, lỗi cạnh ô nhập
- [x] 5.2 Màn hình gửi nhận: chọn file, đồng ý hoặc từ chối, tiến độ, tải về, xác nhận đã lưu, mất kết nối
- [x] 5.3 Hỏi lại khi rời trang mà còn file chưa lưu
- [x] 5.4 Dùng được bằng bàn phím, có focus ring, mọi ô nhập và nút có tên truy cập

## 6. Kiểm tra

- [x] 6.1 Chạy test Go, test frontend, kiểm tra type và build; ghi lại kết quả
- [x] 6.2 Thử gửi hai chiều giữa hai tab trên MacBook, so SHA-256 của file gốc và file nhận (SHA-256 khớp; trình duyệt thử nghiệm không phân giải được tên `.local` nên bài thử thay bằng IP Wi-Fi; kết nối không thay IP được xác nhận trên máy thật ở 6.3)
- [x] 6.3 PO thử trên Wi-Fi nhà: MacBook sang iPhone và iPhone sang MacBook với PDF, XLSX, CSV và VCF giả
- [x] 6.4 PO thử gửi file 100 MB từ MacBook sang iPhone và lưu ra máy
- [x] 6.5 Cập nhật roadmap trong `docs/Plan` theo những gì đã làm, và ghi lệnh chạy vào README ngắn
