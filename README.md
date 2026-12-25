# Instasend

Gửi file giữa hai máy trong cùng Wi-Fi, không cần tài khoản. Tối đa 100 MB. File đi thẳng giữa hai máy, server chỉ giúp hai máy tìm thấy nhau.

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
