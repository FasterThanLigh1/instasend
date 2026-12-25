# Instasend

Gửi file giữa hai máy trong cùng Wi-Fi, không cần tài khoản. File đi thẳng giữa hai máy, server chỉ giúp hai máy tìm thấy nhau.

**Dùng ngay: https://instasend-lwnd.onrender.com**

Nếu 15 phút không có ai dùng, lần mở tiếp theo có thể mất khoảng một phút. Hiện chỉ gửi file giả, chưa gửi danh sách liên hệ thật.

## Cách dùng

1. Mở trang trên cả hai máy, dùng chung một Wi-Fi.
2. Trên một máy, quét mã QR của máy kia bằng app Camera, hoặc nhập ID và password của máy kia.
3. Máy kia bấm **Chấp nhận**.
4. Bấm **Chọn file** để gửi. Người nhận bấm **Nhận**, rồi **Tải về**.
5. Khi file đã nằm trong máy, người nhận bấm **Đã lưu** để xóa file khỏi trang.

Cả hai máy đều gửi và nhận được, mỗi chiều một file một lúc. Giữ trang mở trên cả hai máy cho đến khi lưu xong.

## Giới hạn

- Máy nhận giữ tối đa 100 MB, tính cả các file chưa bấm **Đã lưu**.
- Mã hết hạn sau 10 phút nếu chưa có máy nào kết nối.
- Chưa hỗ trợ hai máy khác mạng, VPN hoặc 4G. Wi-Fi khách thường chặn hai máy nối với nhau.
- Giao diện có tiếng Việt và tiếng Anh.

## Chạy trên máy

Cần Go 1.27 và Node 24.

```sh
(cd web && npm ci && npm run build)
(cd server && go run .)
```

Mở địa chỉ mà server in ra trên cả hai máy. Nếu có nhiều địa chỉ, chọn địa chỉ Wi-Fi, thường bắt đầu bằng `192.168.`. Cách này dùng HTTP, nên chỉ gửi file giả.

Hoặc chạy bằng Docker, rồi mở `http://<IP Wi-Fi của máy>:8080`:

```sh
docker build -t instasend .
docker run --rm -p 8080:8080 instasend
```

## Deploy lên Render

Bản đang chạy tự cập nhật sau mỗi lần push lên `main`. Để tạo một bản mới:

1. Trên Render, chọn **New → Blueprint** và nối với repo này. Render đọc cấu hình từ `render.yaml`.
2. Mở địa chỉ `https://….onrender.com` mà Render cấp.

Chỉ chạy một instance, vì room nằm trong RAM.

| Biến môi trường | Ý nghĩa | Mặc định |
| --- | --- | --- |
| `PORT` | Cổng của server | `8080` |
| `CLIENT_IP_HEADER` | Header chứa IP thật của client. Chỉ đặt khi proxy phía trước luôn ghi đè header này. | Trống: dùng IP của kết nối |

## Kiểm tra

```sh
(cd server && go vet ./... && go test -race ./...)
(cd web && npm test && npm run typecheck)
```

## Cấu trúc

- `server/`: server Go, giữ room trong RAM và nhúng sẵn frontend đã build.
- `web/`: frontend Vue 3, TypeScript, Tailwind và shadcn-vue.
- `openspec/specs/`: mô tả hành vi của từng tính năng.
- `PRODUCT.md`: người dùng, phạm vi và nguyên tắc của sản phẩm.
- `CLAUDE.md`: quy tắc viết code.
