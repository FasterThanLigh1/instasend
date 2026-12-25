## Context

Trang hiện vào room qua `Session.join(roomId, password)`, sau khi đã có room riêng. CSP là `default-src 'self'`, nên ảnh `data:` và style viết trong HTML đều bị chặn.

## Goals / Non-Goals

**Goals:**
- Quét QR đi đúng con đường của nhập tay, không có luồng ghép thứ hai.
- Không nới CSP, không xin quyền mới.

**Non-Goals:**
- Hỗ trợ trình duyệt nhúng trong app chat. Việc lưu file ở đó không chắc chắn, nên trang hướng người dùng tới app Camera.

## Decisions

**1. Địa chỉ dạng `<origin>/#481516-K7QRT9`.** Trình duyệt không gửi phần sau `#` lên server, nên password không vào log của Render. Lấy `location.origin` để chạy đúng cả trên Render lẫn IP nội bộ. Một module riêng ngoài Vue tạo và đọc địa chỉ này. Địa chỉ sai dạng thì bỏ qua. Server vẫn kiểm tra mọi giá trị.

**2. Tự gửi yêu cầu, không bắt bấm Kết nối.** Quét mã đã thể hiện ý muốn kết nối, và máy A còn phải chấp nhận. Phương án khác là điền sẵn form rồi chờ bấm, an toàn hơn chút ít nhưng thêm một bước cho mọi lần dùng.

**3. Dùng lại luồng vào room hiện có.** Trang lấy room riêng như bình thường, rồi gọi `join` khi room sẵn sàng. Tốn thêm một lượt gửi nhận, đổi lại không phải sửa server và khi thất bại thì quay về đúng form nhập mã. Trong lúc đó trang giữ "Đang lấy mã…", để mã của máy B không nháy lên. ID và password từ QR được điền vào form trước khi gửi.

**4. Xóa mã khỏi thanh địa chỉ bằng `history.replaceState`** trước khi kết nối. Nhờ vậy tải lại trang không gửi lại yêu cầu cũ.

**5. Nghe cả `hashchange`.** Trình duyệt, nhất là Chrome trên Android, có thể mở mã vừa quét trong tab Instasend có sẵn. Khi chỉ phần sau `#` thay đổi thì trang không tải lại. Nếu tab đang nối hoặc đã nối với máy khác thì chỉ xóa mã khỏi địa chỉ. Các trường hợp còn lại thì bỏ mã đang hiện và bắt đầu phiên mới với mã vừa quét.

**6. Bỏ token vào lại đã lưu khi mở từ QR.** Nếu không, trang sẽ vào lại room cũ rồi rời đi ngay, và một yêu cầu đang chờ ở room cũ có thể chen vào giữa.

**7. Dùng `uqr` để tạo QR.** MIT, không có dependency, khoảng 8 KB sau nén khi lấy cả gói. Tự viết phần mã hóa QR tốn vài trăm dòng khó kiểm tra. `qrcode` kéo theo 3 dependency, còn `qrcode-generator` có gói cài lớn hơn nhiều. Khóa đúng phiên bản trong `package-lock.json`.

**8. Vẽ bằng một `<path>` SVG trong template Vue.** Cách này không cần `v-html` hay ảnh `data:`, nên CSP giữ nguyên.
- Ô đen trên nền trắng, có viền trắng 4 ô, ở cả hai giao diện, vì nhiều máy quét không đọc được QR đảo màu. Hai màu này là biến theme riêng.
- Mức sửa lỗi M. Địa chỉ hiện tại cho ra 41 ô mỗi chiều, tính cả viền. Hiện ở cỡ 12rem thì mỗi ô khoảng 4,7 px.
- SVG có tên cho trình đọc màn hình.

**9. Một dòng dưới QR: "Quét bằng app Camera trên điện thoại kia".** Dòng này cần thiết vì người dùng có thể quét bằng app chat, nơi trang mở trong trình duyệt nhúng.

## Risks / Trade-offs

- [Người dùng quét bằng app chat và không lưu được file] → Dòng hướng dẫn nói rõ app Camera. PO thử một lần bằng app chat công ty hay dùng để biết kết quả thật.
- [QR lạ đưa máy B vào room của người khác] → Không file nào tự gửi hay tự nhận. Rủi ro giống khi nhập mã do người lạ đưa.
- [Người khác chụp được QR] → Giống khi thấy ID và password: máy A phải chấp nhận, và mã hết hạn sau 10 phút.
- [Lịch sử trình duyệt có thể còn giữ địa chỉ gốc] → Mã chỉ dùng được tới khi room đóng.
- [QR đẩy form nhập mã xuống dưới trên điện thoại] → Chấp nhận. Người nhập tay cuộn thêm một đoạn. Khi có lỗi, trang tự cuộn tới lỗi, vì người vừa quét chỉ nhìn thấy phần đầu trang.
