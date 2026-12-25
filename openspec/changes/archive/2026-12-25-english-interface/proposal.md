## Why

Mọi người trong công ty đều dùng Instasend, nhưng giao diện chỉ có tiếng Việt. Người không đọc được tiếng Việt không biết phải làm gì, nhất là khi có lỗi.

## What Changes

- Toàn bộ chữ trên trang có tiếng Việt và tiếng Anh, kể cả thông báo lỗi và chữ cho trình đọc màn hình.
- Lần đầu mở, trang theo ngôn ngữ của trình duyệt: tiếng Việt hoặc tiếng Anh, tùy ngôn ngữ nào được ưu tiên trước. Nếu không có cả hai thì dùng tiếng Anh.
- Góc trên bên phải có một nút đổi ngôn ngữ. Nút ghi tên ngôn ngữ kia: "English" hoặc "Tiếng Việt". Trang nhớ lựa chọn cho lần sau.
- Đổi ngôn ngữ không làm mất mã, kết nối, file hay nội dung đang nhập.
- Mỗi máy dùng ngôn ngữ riêng. Hai người nối với nhau không cần cùng ngôn ngữ.

**Chưa làm ở bước này:** ngôn ngữ thứ ba, sửa lại câu chữ tiếng Việt hiện có, gửi nhiều file một lần.

## Capabilities

### New Capabilities

- `interface-language`: chọn, nhớ và đổi ngôn ngữ của giao diện.

### Modified Capabilities

Không có.

## Impact

- `web/`: gom mọi chữ vào một chỗ theo từng ngôn ngữ, thêm nút đổi ngôn ngữ. Không thêm thư viện.
- `server/signaling`: chỉ gửi mã lỗi, không gửi câu tiếng Việt nữa.
- `CLAUDE.md`: sửa quy tắc báo lỗi cho khớp: server gửi mã, trang hiện câu chữ.
- `PRODUCT.md`: chuyển tiếng Anh sang phần đã có, ghi các thuật ngữ tiếng Anh.
