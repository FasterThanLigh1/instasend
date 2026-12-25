## ADDED Requirements

### Requirement: Hiện mã QR
Trang SHALL hiện một mã QR cùng lúc với ID và password. Mã QR MUST chứa địa chỉ của chính trang đang mở cùng ID và password hiện tại, và quét được ở cả giao diện sáng và tối.

#### Scenario: Hiện mã
- **WHEN** trang hiện ID và password
- **THEN** trang hiện mã QR ứng với đúng ID và password đó

#### Scenario: Mã thay đổi
- **WHEN** người dùng lấy mã mới, hoặc server đổi password
- **THEN** mã QR đổi theo ngay

### Requirement: Vào room bằng mã QR
Khi được mở từ mã QR, trang SHALL tự gửi yêu cầu vào room mà không cần người dùng gõ hay bấm gì. Yêu cầu này MUST qua cùng các kiểm tra và giới hạn như khi nhập tay, và máy A vẫn MUST chấp nhận trước khi hai máy kết nối.

#### Scenario: Quét mã còn dùng được
- **WHEN** máy B quét QR của máy A bằng app Camera và mở trang
- **THEN** máy B thấy đang chờ chấp nhận, và máy A thấy yêu cầu kết nối

#### Scenario: Mã không còn dùng được
- **WHEN** máy B quét QR đã hết hạn hoặc có password cũ
- **THEN** máy B thấy lỗi ở form nhập mã, với ID và password từ QR đã điền sẵn

#### Scenario: Quét lần nữa khi trang đã mở
- **WHEN** trình duyệt mở mã QR vừa quét trong tab Instasend có sẵn, và tab đó chưa nối với máy nào
- **THEN** trang gửi yêu cầu vào room theo mã vừa quét

#### Scenario: Quét khi đang nối với máy khác
- **WHEN** trình duyệt mở mã QR trong tab đang nối với một máy khác
- **THEN** kết nối và các file trong tab đó được giữ nguyên

#### Scenario: Địa chỉ không đúng dạng
- **WHEN** phần sau dấu `#` của địa chỉ không phải một mã hợp lệ
- **THEN** trang mở như bình thường

### Requirement: Giữ kín password trong địa chỉ
Password trong địa chỉ QR MUST NOT được gửi tới server web khi tải trang, và trang SHALL xóa nó khỏi thanh địa chỉ ngay khi mở.

#### Scenario: Tải trang từ QR
- **WHEN** trang được mở từ mã QR
- **THEN** yêu cầu tải trang không chứa ID và password, và thanh địa chỉ không còn chúng sau khi trang mở
