# nearby-devices Specification

## Purpose
Cho người dùng thấy các máy đang mở Instasend trên cùng mạng và xin kết nối bằng một lần chạm, không cần đọc mã hay quét QR.
## Requirements
### Requirement: Danh sách thiết bị ở gần
Trang SHALL hiện các máy khác đang mở Instasend trên cùng mạng, gồm loại máy và ID, và SHALL tự cập nhật khi danh sách thay đổi. Hai máy được coi là cùng mạng khi server thấy cùng một địa chỉ IP công cộng, hoặc khi cả hai kết nối tới server từ địa chỉ nội bộ. Danh sách MUST chỉ gồm máy đang kết nối tới server và chưa có máy nào vào hoặc đang chờ vào.

#### Scenario: Hai máy cùng mạng
- **WHEN** hai máy trên cùng mạng cùng mở trang
- **THEN** mỗi máy thấy loại máy và ID của máy kia, và không thấy chính mình

#### Scenario: Máy rời đi
- **WHEN** một máy trong danh sách đóng trang, mất kết nối tới server hoặc hết hạn mã
- **THEN** máy đó biến mất khỏi danh sách của các máy khác mà không cần tải lại trang

#### Scenario: Máy đang bận
- **WHEN** một máy đang có yêu cầu chờ trả lời hoặc đã nối với máy khác
- **THEN** máy đó không hiện trong danh sách của các máy còn lại

#### Scenario: Máy bận trở lại rảnh
- **WHEN** máy A từ chối yêu cầu, hoặc máy đang chờ hủy yêu cầu
- **THEN** máy A hiện lại trong danh sách

#### Scenario: Đổi mạng
- **WHEN** một máy vào lại room từ một mạng khác
- **THEN** máy đó chuyển sang danh sách của mạng mới và biến mất khỏi danh sách của mạng cũ

#### Scenario: Không có máy nào
- **WHEN** không có máy nào khác trên cùng mạng
- **THEN** trang hướng dẫn mở Instasend trên máy kia, cùng Wi-Fi

### Requirement: Không lộ máy ở mạng khác
Server MUST chỉ gửi loại máy và ID của các máy cùng mạng, và MUST NOT gửi password, token hay địa chỉ IP của chúng. Khi không xác định được mạng của một máy, server MUST NOT đưa máy đó vào danh sách nào và MUST NOT gửi cho nó máy nào.

#### Scenario: Khác mạng
- **WHEN** hai máy ở hai mạng khác nhau cùng mở trang
- **THEN** không máy nào thấy máy kia

#### Scenario: Không rõ mạng
- **WHEN** server chạy sau proxy nhưng yêu cầu không có header chứa IP của client
- **THEN** máy đó thấy danh sách trống, và vẫn kết nối được bằng mã hoặc QR

#### Scenario: Loại máy không hợp lệ
- **WHEN** một client gửi loại máy ngoài các giá trị đã định
- **THEN** server từ chối message đó, và không máy nào nhận được giá trị này

### Requirement: Chạm để xin kết nối
Khi người dùng chạm vào một máy trong danh sách, hệ thống SHALL gửi yêu cầu kết nối tới máy đó mà không cần password. Server MUST kiểm tra hai máy cùng mạng, và máy được chạm vẫn MUST chấp nhận trước khi hai máy kết nối.

#### Scenario: Chạm vào máy đang rảnh
- **WHEN** máy B chạm vào máy A trong danh sách
- **THEN** máy A thấy yêu cầu kèm loại máy và ID của máy B, còn máy B thấy đang chờ máy nào, ID của chính nó và nút Hủy

#### Scenario: Máy kia vừa rời đi
- **WHEN** máy B chạm vào một máy không còn mở, hoặc gửi ID của một máy ở mạng khác
- **THEN** máy B thấy cùng một thông báo là máy đó không còn ở đây, hiện cạnh danh sách, và mã của máy B vẫn dùng được

#### Scenario: Máy kia vừa nhận yêu cầu khác
- **WHEN** máy B chạm vào một máy vừa có máy khác xin vào
- **THEN** máy B thấy thông báo máy đó đang bận, và hai máy kia không bị ảnh hưởng

#### Scenario: Chạm khi đang có người xin vào
- **WHEN** người dùng chạm vào máy C đúng lúc yêu cầu của máy A vừa tới
- **THEN** trang hiện yêu cầu của máy A để trả lời, và không gửi yêu cầu tới máy C

#### Scenario: Đang kết nối lại
- **WHEN** trang đang mất kết nối tới server
- **THEN** các máy trong danh sách không bấm được cho tới khi kết nối lại

### Requirement: Hai máy chạm vào nhau
Khi máy A chạm vào máy B trong lúc máy B đang xin vào máy A, server SHALL coi lần chạm đó là chấp nhận.

#### Scenario: Cùng chạm vào nhau
- **WHEN** hai người chạm vào máy của nhau gần như cùng lúc
- **THEN** hai máy kết nối với nhau mà không ai phải bấm Chấp nhận

### Requirement: Dùng danh sách bằng bàn phím và trình đọc màn hình
Mỗi máy trong danh sách SHALL chọn được bằng bàn phím và có tên đọc được gồm loại máy và ID. Khi máy đang được focus biến mất, trang MUST NOT làm mất vị trí focus của người dùng.

#### Scenario: Chọn bằng bàn phím
- **WHEN** người dùng focus vào một máy và bấm Enter
- **THEN** trang gửi yêu cầu kết nối giống như khi chạm

#### Scenario: Máy đang focus biến mất
- **WHEN** máy đang được focus rời khỏi danh sách
- **THEN** focus chuyển tới một phần tử còn lại trong khu vực danh sách, không quay về đầu trang
