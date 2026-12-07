# CHƯƠNG 3. PHÂN TÍCH VÀ THIẾT KẾ

## 3.1. Yêu cầu chức năng và phi chức năng

@table Bảng 3.1. Yêu cầu và tiêu chí kiểm chứng
| Nhóm | Tiêu chí |
| Danh mục và kho | Khách lọc được sản phẩm, quản trị điều chỉnh kho có lịch sử, giao dịch thiếu hàng không làm kho âm. |
| Giỏ và đơn | Tổng tiền được xác nhận khi checkout, gửi lại cùng yêu cầu chỉ tạo một đơn, hủy hợp lệ hoàn kho một lần. |
| Thanh toán, coupon và đánh giá | COD và mô phỏng có trạng thái riêng, coupon được kiểm điều kiện, review cần đơn đã giao. |
| Quyền và phiên | Chức năng quản trị yêu cầu quyền Admin. Khách chỉ đọc và sửa tài nguyên của mình. |
| Thông báo và quan sát | Thay đổi đơn sinh thông báo, giao lại sự kiện không nhân bản thông báo, monitor phân biệt mất dữ liệu với số 0. |

Khách bắt đầu hành trình từ danh mục rồi đăng nhập để tạo đơn. Khi tổng tiền thay đổi hoặc số lượng không còn đủ, Viewer hiển thị trạng thái để khách kiểm lại trước khi tiếp tục. Admin có thể xác nhận và chuyển đơn theo quy tắc. Trạng thái sau cùng hiển thị qua lịch sử và thông báo [2], [4].

@figure use-case.png Hình 3.1. Hành trình mua hàng và điểm tham gia của quản trị viên
---
## 3.2. Kiến trúc logic và triển khai local

Viewer và WAS giao tiếp qua HTTP. WAS tách các mô-đun theo nghiệp vụ như tài khoản, catalog, giỏ và đơn, cùng dùng một cơ sở dữ liệu. Worker chạy tiến trình riêng cho chuyển sự kiện và thông báo. Nginx làm điểm vào trên Docker. Prometheus thu thập chỉ số của API và worker. Khi người quản trị mở monitor, Viewer gọi WAS để nhận ảnh chụp trạng thái và lịch sử đo [1], [2], [5].

@figure kien-truc.png Hình 3.2. Luồng nghiệp vụ và luồng quan sát trong môi trường local

Giải pháp giữ một mô hình dữ liệu giao dịch chung để checkout có thể ghi đồng thời thay đổi đơn, kho và thanh toán. Việc chuyển thông báo ra worker giảm phụ thuộc vào độ sẵn sàng của broker trong giao dịch đặt hàng. Khi RabbitMQ gián đoạn, sự kiện đã lưu có thể được chuyển tiếp sau khi broker phục hồi.
---
## 3.3. Thiết kế dữ liệu

Mô hình dưới đây tập trung vào các quan hệ phục vụ mua hàng. Trong lược đồ hiện tại, tiến trình migration quản lý phiên bản 5 với 27 bảng ứng dụng. Những bảng hỗ trợ như phiên, mã làm mới, lịch sử trạng thái và nhật ký sự kiện thuộc cùng lược đồ [1], [2].

@figure erd.png Hình 3.3. Quan hệ rút gọn của giỏ hàng, đơn và kho

@table Bảng 3.2. Dữ liệu cốt lõi
| Nhóm thực thể | Quy tắc cần giữ |
| Tài khoản, địa chỉ, phiên | Địa chỉ và phiên gắn với người dùng. Các yêu cầu riêng tư được kiểm tra chủ sở hữu. |
| Sản phẩm, kho, biến động | Sản phẩm nhận diện bằng SKU. Tồn kho hiện hành được đối chiếu với các biến động. |
| Đơn, chi tiết, thanh toán | Đơn lưu thông tin giá tại lúc mua. Một đơn có một thanh toán và có thể có nhiều lượt thử mô phỏng. |
| Coupon, đánh giá, thông báo | Lượt dùng coupon gắn với đơn. Review gắn khách và sản phẩm. Thông báo được đọc theo chủ sở hữu. |
---
## 3.4. Checkout và chuyển trạng thái đơn

Khách đã đăng nhập chọn địa chỉ và gửi yêu cầu đặt hàng cùng khóa lũy đẳng. WAS xác minh giỏ, sản phẩm, tồn kho, coupon và tổng tiền. Khi dữ liệu hợp lệ, hệ thống lưu đơn và chi tiết, trừ kho, ghi thanh toán chờ, ghi outbox và dọn giỏ trong giao dịch. Yêu cầu gửi lại với cùng khóa và nội dung nhận kết quả trước đó [2].

@figure checkout-replay.png Hình 3.4. Cách Daisy xử lý yêu cầu checkout được gửi lại

@figure trang-thai.png Hình 3.5. Các trạng thái chính của đơn hàng

Đơn COD chờ quản trị xác nhận. Sau khi đã xác nhận, đơn được xử lý, giao vận và hoàn thành. Thanh toán COD chuyển sang đã trả khi giao thành công. Đơn chờ hoặc đã xác nhận có thể hủy nếu đủ điều kiện và chưa trả tiền. Hủy hợp lệ hoàn kho đúng một lần.

Với thanh toán mô phỏng, một lần thử thất bại để đơn và thanh toán ở trạng thái chờ, cho phép tạo lần thử mới. Lần thử thành công đánh dấu đã trả tiền và xác nhận đơn. Nhánh kết thúc thất bại của đơn được quản trị xử lý theo quy tắc, tách riêng với thất bại của một lần thử [2].
---
## 3.5. Thiết kế giao diện API

Viewer biểu diễn tiến trình mua hàng và lỗi theo ngữ cảnh tác vụ. WAS thực thi quy tắc quyền và nhất quán tại điểm nhận yêu cầu. Bảng dưới tổng hợp một số nhóm API, đối chiếu hợp đồng hiện hành [2].

@table Bảng 3.3. Nhóm API đại diện
| Phương thức và đường dẫn | Người dùng | Kết quả nghiệp vụ |
| GET /api/v1/products | Công khai | Danh sách sản phẩm theo truy vấn và danh mục. |
| POST /api/v1/auth/login | Công khai | Thiết lập phiên sau khi xác thực. |
| POST /api/v1/orders | Khách hàng | Tạo đơn từ giỏ và thông tin giao hàng, trả đơn hoặc lỗi điều kiện. |
| GET /api/v1/orders | Khách hàng | Danh sách đơn thuộc tài khoản. |
| GET /api/v1/admin/monitor | Admin | Trạng thái dịch vụ và lịch sử chỉ số. |

## 3.6. Luồng sự kiện và quan sát

@figure su-kien.png Hình 3.6. Từ thay đổi đơn hàng đến thông báo

Trạng thái monitor được lấy từ các kiểm tra kết nối và chỉ số đo. Khi nguồn đo gián đoạn, màn hình báo thiếu mẫu hoặc giữ dữ liệu cũ kèm thời điểm cập nhật. Luồng này hỗ trợ phân tích lỗi trong demo, kể cả khi API nghiệp vụ vẫn trả lời [5].
