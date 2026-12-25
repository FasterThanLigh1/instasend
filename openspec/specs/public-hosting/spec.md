# public-hosting Specification

## Purpose
Cho người dùng mở app qua HTTPS từ một địa chỉ công khai, không cần tên miền riêng và không cần cài chứng chỉ lên máy.
## Requirements
### Requirement: Truy cập qua HTTPS
Bản chạy công khai SHALL phục vụ trang web và signaling qua HTTPS với chứng chỉ mà trình duyệt tin sẵn.

#### Scenario: Mở trang trên iPhone
- **WHEN** người dùng mở địa chỉ công khai của app
- **THEN** trang mở được mà không có cảnh báo chứng chỉ, và signaling dùng kết nối mã hóa

#### Scenario: Mở bằng HTTP
- **WHEN** người dùng mở địa chỉ công khai bằng `http://`
- **THEN** trình duyệt được chuyển sang HTTPS

### Requirement: Không ghi mã vào log
Server MUST NOT ghi password hoặc nội dung signaling vào log.

#### Scenario: Nhập sai mã
- **WHEN** một máy nhập sai ID hoặc password
- **THEN** log của server không chứa giá trị đã nhập

