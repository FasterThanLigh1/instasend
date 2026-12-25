# interface-language Specification

## Purpose
Cho mỗi người dùng Instasend bằng tiếng Việt hoặc tiếng Anh, độc lập với ngôn ngữ trên máy của người kia.
## Requirements
### Requirement: Chọn ngôn ngữ ban đầu
Khi người dùng chưa từng chọn, trang SHALL dùng ngôn ngữ đứng trước trong danh sách ưu tiên của trình duyệt, xét giữa tiếng Việt và tiếng Anh. Nếu danh sách không có cả hai, trang SHALL dùng tiếng Anh.

#### Scenario: Trình duyệt tiếng Việt
- **WHEN** người dùng mở trang lần đầu bằng trình duyệt ưu tiên tiếng Việt
- **THEN** trang hiện tiếng Việt

#### Scenario: Trình duyệt tiếng Anh
- **WHEN** người dùng mở trang lần đầu bằng trình duyệt ưu tiên tiếng Anh
- **THEN** trang hiện tiếng Anh

#### Scenario: Ngôn ngữ khác
- **WHEN** trình duyệt không khai tiếng Việt lẫn tiếng Anh
- **THEN** trang hiện tiếng Anh

### Requirement: Đổi ngôn ngữ
Trang SHALL có nút đổi ngôn ngữ ở cùng một chỗ trên mọi màn hình, và SHALL nhớ lựa chọn trên trình duyệt đó. Đổi ngôn ngữ MUST NOT làm gián đoạn việc đang làm.

#### Scenario: Đổi khi đang hiện mã
- **WHEN** người dùng đổi ngôn ngữ khi đang hiện mã và đã nhập dở mã của máy kia
- **THEN** mọi chữ đổi ngay, còn mã của máy này và nội dung đã nhập giữ nguyên

#### Scenario: Đổi khi đang gửi file
- **WHEN** người dùng đổi ngôn ngữ khi đang gửi hoặc nhận file
- **THEN** file vẫn truyền tiếp, và các file chưa lưu vẫn còn

#### Scenario: Đổi khi đang có lỗi
- **WHEN** trang đang hiện một lỗi hoặc thông báo và người dùng đổi ngôn ngữ
- **THEN** lỗi hoặc thông báo đó hiện bằng ngôn ngữ mới

#### Scenario: Mở lại trang
- **WHEN** người dùng đã chọn ngôn ngữ rồi mở lại trang
- **THEN** trang dùng ngôn ngữ đã chọn, dù trình duyệt ưu tiên ngôn ngữ khác

#### Scenario: Trình duyệt không cho lưu
- **WHEN** trình duyệt chặn việc lưu lựa chọn
- **THEN** nút đổi ngôn ngữ vẫn dùng được cho tới khi đóng trang

### Requirement: Đủ hai ngôn ngữ
Mọi chữ do Instasend hiện ra SHALL có ở cả hai ngôn ngữ, kể cả lỗi từ server và tên cho trình đọc màn hình. Trang MUST khai đúng ngôn ngữ đang hiện cho trình duyệt.

#### Scenario: Lỗi từ server
- **WHEN** server từ chối một yêu cầu khi trang đang dùng tiếng Anh
- **THEN** người dùng thấy lý do và cách xử lý bằng tiếng Anh

#### Scenario: Hai máy khác ngôn ngữ
- **WHEN** một máy dùng tiếng Việt nối với một máy dùng tiếng Anh
- **THEN** mỗi máy thấy ngôn ngữ của mình, và gửi file như bình thường

