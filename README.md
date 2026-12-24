# Instasend

Gửi file giữa hai máy trong cùng Wi-Fi, không cần tài khoản. Tối đa 100 MB.

Bản này chưa có HTTPS và chưa chống dò password. Chỉ dùng ở Wi-Fi nhà với file giả.

## Chạy

Cần Go 1.27 và Node 24.

```sh
(cd web && npm ci && npm run build)
(cd server && go run .)
```

Mở địa chỉ mà server in ra trên cả hai máy. Nếu có nhiều địa chỉ, chọn địa chỉ Wi-Fi, thường bắt đầu bằng `192.168.`.

## Kiểm tra

```sh
(cd server && go vet ./... && go test -race ./...)
(cd web && npm test && npm run typecheck)
```
