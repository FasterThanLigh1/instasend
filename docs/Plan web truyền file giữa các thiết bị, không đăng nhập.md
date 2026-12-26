# Plan: web truyền file giữa các thiết bị, không đăng nhập

Plan kỹ thuật · 24/12/2026

## Mục tiêu và phạm vi

Tool nội bộ công ty, chỉ làm một việc: truyền file giữa hai máy, chủ yếu là report và danh bạ, hiếm khi quá 50 MB. Mở web trên máy A là có ngay ID và password. Máy B chạm vào máy A trong danh sách thiết bị ở gần (hoặc quét QR, nhập mã), kết nối, rồi gửi file qua lại.

- **Có:** gửi hai chiều, nhiều file (gửi lần lượt), tổng tối đa 100 MB mỗi lượt gửi, thanh tiến độ, danh sách thiết bị ở gần, QR, chạy trên Safari iOS và Chrome Android/desktop, hai máy cùng một Wi-Fi.
- **Không có:** lưu file trên server, lịch sử, tài khoản, app native, resume file, gửi text/clipboard, PWA, PAKE. Khác subnet, VPN và 4G để sau.

**Thành công của bản đầu:** hai máy gửi được file cho nhau, cả hai chiều, qua cùng Wi-Fi ở nhà.

Ưu tiên đơn giản. Tính năng ngoài danh sách "Có" thì không làm.

## Công nghệ

| Phần | Chọn | Lý do |
| --- | --- | --- |
| Truyền file | WebRTC DataChannel | Đi thẳng giữa hai máy khi được, có mã hóa sẵn |
| Signaling | Go + WebSocket | Chỉ chuyển vài message, một binary là đủ |
| Frontend | Vue 3 + TypeScript + Vite | Bạn đã quen |
| Triển khai | Go nhúng frontend bằng `go:embed`, đóng gói bằng Docker, chạy trên Render | Render lo HTTPS, không cần tên miền |

Bước 1 thử bằng HTTP qua IP nội bộ, chỉ với file giả. Từ bước 2, HTTPS là bắt buộc, kể cả trong mạng nội bộ, vì Wake Lock chỉ chạy trên HTTPS và password không được gửi dạng rõ qua mạng.

## Kiến trúc và luồng kết nối

```
Máy A  <-- WebSocket -->  Go signaling  <-- WebSocket -->  Máy B
Máy A  <=========== WebRTC: trực tiếp ===========>  Máy B
```

1. A mở web, server cấp room ID 6 số, password ngẫu nhiên và token vào lại room, giữ trong RAM.
2. B chạm vào A trong danh sách các máy có cùng IP công cộng, hoặc quét QR, hoặc nhập ID + password.
3. Server kiểm tra, A thấy loại máy và ID của B rồi bấm chấp nhận. Nếu hai người chạm vào nhau thì không cần bấm.
4. Server chuyển offer, answer và ICE candidate.
5. Hai máy mở DataChannel và gửi file.

Không cần database. Server restart thì người dùng chỉ việc lấy mã mới.

### Vòng đời room

- Hết hạn sau 10 phút nếu máy A chưa chấp nhận máy nào, trừ khi máy A đang có mặt và có máy đang chờ. Sau khi ghép, room sống theo kết nối WebSocket, vì server không thấy được file đang truyền.
- Máy A mất WebSocket khi đang hiện mã thì room vẫn giữ tới khi hết hạn. Trang tự vào lại bằng token bí mật, để người dùng chuyển sang app chat gửi mã hoặc tải lại trang mà không mất mã.
- Mỗi room chỉ hai máy.

## Truyền và lưu file

- Đọc file theo chunk bằng `Blob.slice`, mỗi chunk 64 KB. Bên gửi không đọc cả file vào RAM.
- Kiểm soát backpressure bằng `bufferedAmount` và `bufferedAmountLowThreshold`, nếu không buffer sẽ đầy và kết nối đứt.
- Gửi metadata (tên, size, type) trước, bên nhận bấm đồng ý rồi mới truyền.
- Bên nhận từ chối lượt gửi quá 100 MB, và dừng nếu nhận nhiều byte hơn metadata đã khai.
- Bên nhận giữ các chunk trong RAM, đủ file thì ghép thành `Blob` và cho bấm tải về.
- Tổng file đang giữ trong RAM không quá 100 MB, tính cả file của lượt trước chưa lưu. Giải phóng khi người dùng xác nhận đã lưu hoặc đóng phiên. Không giải phóng ngay sau khi bấm tải, vì trình duyệt không báo khi nào lưu xong.
- Điện thoại khóa màn hình hoặc chuyển app có thể làm đứt kết nối. Dùng Wake Lock và nhắc người dùng giữ tab mở. Đứt giữa chừng thì gửi lại file đó.

## Bảo mật và chống lạm dụng

- Password sinh ngẫu nhiên, ít nhất 6 ký tự, bỏ các ký tự dễ nhầm.
- Một IP nhập sai 5 lần ở một room thì bị chặn khỏi room đó, không hủy room. Room bị sai tổng cộng 20 lần thì đổi password và báo cho máy A.
- Rate limit theo IP cho tạo room và join. Đặt ngưỡng rộng (30 lần mỗi phút), vì cả văn phòng có thể chung một IP. Lấy IP thật từ header mà client không giả được.
- Máy A thấy thông báo và bấm chấp nhận trước khi B vào.
- QR đặt secret sau dấu `#` để không nằm trong log HTTP.
- WebRTC mã hóa đường truyền. Người dùng vẫn phải tin nơi chạy signaling server. Trước khi gửi danh bạ thật, công ty phải chấp nhận Render hoặc chuyển image sang server công ty.

## Hosting và chi phí

Dùng Render bản miễn phí khi thử. Bản này ngủ sau 15 phút không dùng, lần mở sau chờ khoảng 1 phút. Lên gói trả phí khi cả công ty dùng.

File đi thẳng giữa hai máy nên không tốn phí relay.

## Lộ trình

1. **Prototype:** signaling Go, chunk, backpressure, gửi từng file giữa hai máy thật trong cùng Wi-Fi ở nhà, thử cả file 100 MB trên iPhone thật.
2. **Chạy thật:** HTTPS trên Render, chống dò mã, rate limit, mã hết hạn, giữ màn hình sáng, thử iPhone, Android và laptop trong cùng Wi-Fi.
3. **Dễ dùng cho hai người:** vào lại room, rồi QR, rồi giao diện tiếng Việt và tiếng Anh, rồi danh sách thiết bị ở gần. Bước kế tiếp là giữ máy trong danh sách khi trang còn mở. Đặt tên máy và tăng giới hạn cho văn phòng đông người để sau, khi cần.
4. **Hoàn thiện:** chọn nhiều file một lần và thử tổng 100 MB trên máy thật, giao diện mobile, báo lỗi dễ hiểu khi hai máy không nối thẳng được.
5. **Triển khai nội bộ:** chọn gói Render trả phí hoặc server công ty.

## Để sau: khác subnet và VPN

Trình duyệt thường giấu IP nội bộ sau tên mDNS (`.local`), và tên này thường không phân giải được giữa các subnet hoặc qua VPN. Khi đó hai máy có thể không nối thẳng được dù cùng mạng công ty. Wi-Fi bật client isolation cũng chặn nối thẳng. Nếu gặp, phương án là chạy một TURN server (coturn) trong mạng công ty.

## Để sau: file lớn hơn 100 MB

Bên nhận ghi vào OPFS trong Web Worker thay vì giữ trong RAM. Phần kết nối và gửi giữ nguyên.

## Để sau: gửi qua 4G

Cần thêm TURN mà điện thoại ngoài mạng công ty truy cập được: Cloudflare ([1.000 GB miễn phí mỗi tháng, sau đó 0,05 USD/GB](https://developers.cloudflare.com/realtime/turn/faq/)) hoặc coturn tự chạy. Trang web và signaling cũng phải truy cập được từ Internet. Credential TURN phải sống lâu hơn lượt gửi dài nhất và được rate limit.
