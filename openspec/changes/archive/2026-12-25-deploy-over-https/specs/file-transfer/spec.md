## ADDED Requirements

### Requirement: Giữ màn hình sáng
Trang SHALL giữ màn hình sáng khi hai máy đang kết nối, nếu trình duyệt cho phép.

#### Scenario: Đang kết nối
- **WHEN** hai máy đang kết nối và trang đang hiện trên màn hình
- **THEN** màn hình không tự tắt

#### Scenario: Quay lại trang
- **WHEN** người dùng chuyển sang app khác rồi quay lại mà hai máy vẫn còn kết nối
- **THEN** màn hình lại được giữ sáng

#### Scenario: Trình duyệt không cho phép
- **WHEN** trình duyệt không hỗ trợ hoặc từ chối giữ màn hình sáng
- **THEN** trang nhắc người dùng tự giữ màn hình sáng, và việc gửi file vẫn hoạt động

#### Scenario: Kết thúc
- **WHEN** kết nối kết thúc
- **THEN** màn hình tắt lại theo cài đặt của máy
