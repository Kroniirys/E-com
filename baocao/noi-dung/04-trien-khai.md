# CHƯƠNG 4. KẾT QUẢ TRIỂN KHAI

## 4.1. Cửa hàng và dữ liệu demo

Viewer cung cấp tìm kiếm, lọc danh mục, sắp xếp và phân trang. Trang chi tiết tách ảnh, mô tả, giá và tình trạng hàng, còn giỏ dùng thông tin hiện hành để hiển thị số lượng và tổng tiền. Daisy dùng logo chữ nghiêng màu vàng trên nền nâu đậm. Banner trang chủ chỉ gồm tiêu đề và nút khám phá để đưa người mua tới bộ lọc và danh mục sớm hơn. Trên desktop, danh mục có bốn sản phẩm mỗi hàng. Thẻ trình bày ảnh, tên, giá và tình trạng tồn kho theo thứ tự đọc.

@figure cua-hang-daisy.png Hình 4.1. Cửa hàng Daisy với dữ liệu catalog mẫu

Hình 4.1 được chụp trong phiên kiểm giao diện tháng 12/2026. Dữ liệu sản phẩm lấy từ bộ catalog của dự án và được trả qua fixture trình duyệt. Bộ dữ liệu có 48 sản phẩm thuộc 7 nhóm và 90 ảnh Amazon Berkeley Objects (ABO). Giá VND và tồn kho là dữ liệu giả lập để chạy thử. Ảnh và siêu dữ liệu ABO được ghi công theo CC BY 4.0 [7].
---
## 4.2. Mua hàng và quản trị đơn

Khách thêm sản phẩm, chọn địa chỉ và phương thức thanh toán, sau đó kiểm tra tổng tiền trước khi xác nhận. Nếu đang thử cổng mô phỏng, khách có thể quan sát thử thất bại rồi tạo lượt thử mới. Trang theo dõi đơn trình bày lịch sử trạng thái. Thông báo có thể được đọc và trạng thái đã đọc được lưu lại.

@figure thanh-toan-mock-daisy.png Hình 4.2. Chi tiết đơn và lịch sử thanh toán mô phỏng trên Daisy

Giao diện đơn dùng nền kem và sắc vàng để làm rõ bước xử lý hiện tại, trạng thái đã thanh toán và các thông báo xác nhận. Hình 4.2 dùng đơn mẫu có một lần thử thất bại và một lần thử thành công.

---
## 4.3. Quản trị cửa hàng

Quản trị viên dùng khu vực riêng để quản lý đơn, kho, danh mục, người dùng, coupon và đánh giá. Trạng thái của đơn giới hạn thao tác tiếp theo để tránh chuyển bước tùy ý. Khi giao thành công, khách đủ điều kiện đánh giá sản phẩm đã mua. Quản trị viên điều chỉnh khả năng hiển thị của đánh giá theo quy tắc kiểm duyệt [2], [4].

@figure quan-tri-don-daisy.png Hình 4.3. Giao diện quản trị Daisy với một đơn COD đã giao

Hình 4.2 và Hình 4.3 được chụp từ Viewer hiện tại với dữ liệu đơn và địa chỉ mô phỏng. Kết quả kiểm thử luồng thanh toán và quản trị đơn được trình bày riêng theo minh chứng Phase 06 [4].
---
## 4.4. Monitor và công cụ giả lập

Monitor dùng nền kem, thanh điều hướng nâu đậm và các thẻ vàng, mật ong, kem và nâu. Dải trạng thái API, PostgreSQL, Redis, Worker, Prometheus và RabbitMQ nằm trên các thẻ chỉ số. Trạng thái lỗi được nhấn bằng màu đỏ kèm nhãn. Quản trị viên chọn một trong bốn thẻ chính để xem biến động của lưu lượng, p95, tỷ lệ trúng cache hoặc tỷ lệ lỗi máy chủ. Biểu đồ lớn có trục giá trị và đơn vị. Số liệu bổ sung gồm kết nối cơ sở dữ liệu, outbox và trạng thái xử lý của worker [5].

@figure monitor-daisy.png Hình 4.4. Monitor Daisy khi trình diễn một dịch vụ chưa sẵn sàng

Ảnh Hình 4.4 dùng snapshot đo đã lưu và mô phỏng nhãn PostgreSQL chưa sẵn sàng để kiểm hiển thị. Trang trạng thái kết nối, tài liệu API và trang nguồn ảnh cũng dùng nhận diện Daisy. WAS hiển thị Daisy khi đọc tên mặc định cũ và giữ tên riêng đã cấu hình.

Bộ giả lập chuẩn bị nhóm người dùng, sản phẩm và tồn kho riêng trên cơ sở dữ liệu thử nghiệm. Smoke kiểm các kịch bản cố định. Continuous lặp các tương tác có nhịp, áp dụng giới hạn lượt tạo đơn và tiếp tục duyệt danh mục. Dữ liệu dùng để đo kết quả giả lập đã được lưu tách riêng với hình minh họa [6].
---
## 4.5. Thông báo của khách hàng

Trang thông báo giúp khách xem các cập nhật sau khi đặt hàng, như đơn đã được xác nhận hoặc đã chuyển sang giao hàng. Hình 4.5 thể hiện một thông báo chưa đọc được đánh dấu bằng chấm và viền vàng. Người dùng có thể mở chi tiết đơn từ thông báo và đánh dấu đã đọc ngay tại danh sách.

@figure thong-bao-daisy.png Hình 4.5. Trang thông báo Daisy với trạng thái chưa đọc và đã đọc

Hình được chụp từ Viewer hiện tại với dữ liệu minh họa. Việc tạo thông báo qua worker và lưu trạng thái đã đọc được đối chiếu với minh chứng kiểm thử [4], [6].
