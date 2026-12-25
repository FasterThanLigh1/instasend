# file-transfer Specification

## Purpose
Cho hai máy đã kết nối gửi file thẳng cho nhau theo cả hai chiều, với sự đồng ý của bên nhận và không lưu file trên server.
## Requirements
### Requirement: Gửi file hai chiều
Hệ thống SHALL cho cả hai máy gửi file, mỗi chiều một file tại một thời điểm. Nội dung và tên file MUST NOT đi qua server.

#### Scenario: Gửi từ MacBook sang iPhone
- **WHEN** người dùng chọn một file trên MacBook và iPhone đồng ý nhận
- **THEN** iPhone nhận được file có tên, kích thước và nội dung giống file gốc

#### Scenario: Gửi từ iPhone sang MacBook
- **WHEN** người dùng chọn một file trên iPhone và MacBook đồng ý nhận
- **THEN** MacBook nhận được file có tên, kích thước và nội dung giống file gốc

#### Scenario: Hai máy gửi cùng lúc
- **WHEN** cả hai máy gửi file cho nhau cùng lúc
- **THEN** cả hai file đều đến nơi đầy đủ

#### Scenario: File rỗng
- **WHEN** người dùng gửi file 0 byte và bên nhận đồng ý
- **THEN** bên nhận tải được file 0 byte

### Requirement: Bên nhận đồng ý trước khi truyền
Hệ thống SHALL cho bên nhận xem tên và kích thước file, và MUST NOT gửi nội dung trước khi bên nhận đồng ý.

#### Scenario: Từ chối file
- **WHEN** bên nhận từ chối
- **THEN** bên gửi thấy file bị từ chối, và có thể gửi file khác

### Requirement: Giới hạn 100 MB trong bộ nhớ
Bên nhận SHALL giữ tối đa 100 MB (104.857.600 byte), tính cả file đã nhận nhưng chưa xác nhận đã lưu. Bên nhận MUST tự kiểm tra giới hạn này, không dựa vào bên gửi.

#### Scenario: File vượt giới hạn
- **WHEN** người dùng chọn một file lớn hơn 100 MB để gửi
- **THEN** bên gửi báo lỗi ngay cạnh nút chọn file, và không gửi đề nghị

#### Scenario: Không đủ chỗ vì còn file chưa lưu
- **WHEN** file mới cộng với các file chưa xác nhận đã lưu vượt 100 MB
- **THEN** file mới bị từ chối, và cả hai bên thấy lý do

#### Scenario: Nhận nhiều byte hơn đã khai
- **WHEN** bên nhận nhận nhiều byte hơn kích thước đã khai
- **THEN** bên nhận dừng, bỏ dữ liệu của file đó và báo lỗi

### Requirement: Hiện tiến độ và kết quả
Hệ thống SHALL hiện tiến độ ở cả hai máy, và chỉ báo xong ở bên gửi khi bên nhận đã nhận đủ file.

#### Scenario: Gửi xong
- **WHEN** bên nhận đã nhận đủ số byte đã khai
- **THEN** cả hai máy hiện trạng thái hoàn thành

#### Scenario: Đứt giữa chừng
- **WHEN** kết nối bị mất hoặc bên gửi không đọc tiếp được file
- **THEN** cả hai máy báo file chưa gửi xong, và phần đã nhận không được đưa ra để tải

### Requirement: Tải về và giải phóng
Hệ thống SHALL chỉ cho tải file đã nhận đủ, và SHALL giữ file tới khi người dùng xác nhận đã lưu hoặc rời trang.

#### Scenario: Tải lại
- **WHEN** người dùng bấm tải về nhưng chưa xác nhận đã lưu
- **THEN** file vẫn còn và có thể tải lại

#### Scenario: Xác nhận đã lưu
- **WHEN** người dùng xác nhận đã lưu
- **THEN** file biến khỏi danh sách, và dung lượng của nó được trả lại cho giới hạn 100 MB

#### Scenario: Mất kết nối khi còn file chưa lưu
- **WHEN** kết nối bị mất sau khi file đã nhận đủ
- **THEN** người dùng vẫn tải được file đó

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

