## 1. Ngôn ngữ

- [x] 1.1 Module chọn, lưu và đổi ngôn ngữ; kèm test cho thứ tự ưu tiên của trình duyệt, ngôn ngữ lạ, lựa chọn đã lưu, và trình duyệt không cho lưu
- [x] 1.2 Gom mọi câu vào hai object cùng type; kèm test cho câu có số và dung lượng ở cả hai ngôn ngữ

## 2. Dùng trong app

- [x] 2.1 `App.vue` lưu mã thay cho câu; mọi component lấy chữ từ ngôn ngữ hiện tại
- [x] 2.2 Nút đổi ngôn ngữ cạnh tên Instasend, ở cùng chỗ trên mọi màn hình
- [x] 2.3 Server chỉ gửi `reason` và `code`; bỏ `message` ở cả Go và TypeScript, sửa test liên quan

## 3. Kiểm tra

- [x] 3.1 Chạy test Go, test frontend, kiểm tra type và build; ghi lại kết quả
- [x] 3.2 Tìm chữ tiếng Việt còn sót ngoài file câu chữ
- [x] 3.3 Thử trong trình duyệt: ngôn ngữ ban đầu, nhớ lựa chọn, đổi khi đang nhập mã, khi đang có lỗi, và khi đang truyền file; hai máy khác ngôn ngữ
- [x] 3.4 Xem các màn hình ở cỡ điện thoại bằng cả hai ngôn ngữ
- [x] 3.5 Cập nhật `CLAUDE.md` và `PRODUCT.md`
- [x] 3.6 Commit; chỉ push khi PO đồng ý

## 4. Thử thật

- [x] 4.1 PO thử trên bản Render: một máy tiếng Việt, một máy tiếng Anh, gửi file hai chiều, và đọc lại câu chữ tiếng Anh
