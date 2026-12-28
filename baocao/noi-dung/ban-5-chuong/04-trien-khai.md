# CHƯƠNG 4. KẾT QUẢ TRIỂN KHAI

## 4.1. Cửa hàng và dữ liệu demo

Daisy gợi ý khi khách nhập tên hoặc mã sản phẩm. Khách có thể lọc theo phòng, danh mục, giá, đánh giá và tình trạng còn hàng. Mục Xu hướng xếp theo lượt mở trang chi tiết trong bảy ngày. Mục Bán chạy tính số lượng sản phẩm trong các đơn tạo trong 30 ngày gần nhất đã giao và đã thanh toán. Trình duyệt lưu danh sách yêu thích và lịch sử xem để khách dễ tìm lại sản phẩm.

@figure cua-hang-daisy.png Hình 4.1. Cửa hàng Daisy với dữ liệu catalog mẫu

Hình 4.1 ghi lại cửa hàng kết nối với API thử nghiệm. Bộ dữ liệu gồm 154 sản phẩm thuộc 14 danh mục và 301 ảnh từ Amazon Berkeley Objects (ABO), theo giấy phép CC BY 4.0 [7]. Giá, tồn kho và hai chương trình ưu đãi trong hình là dữ liệu mô phỏng.
---
## 4.2. Mua hàng và quản trị đơn

Khách có thể xem nhanh sản phẩm và mở giỏ hàng ngay trên trang danh mục. Khi đặt hàng, khách chọn địa chỉ, phương thức thanh toán và mã ưu đãi. Mã combo yêu cầu ít nhất hai sản phẩm khác nhau. Máy chủ kiểm tra lại giỏ hàng, hạn dùng và số lượt còn lại của mã trước khi tạo đơn.

@figure thanh-toan-mock-daisy.png Hình 4.2. Chi tiết đơn và lịch sử thanh toán mô phỏng trên Daisy

Giao diện đơn dùng nền kem và sắc vàng để làm rõ bước xử lý hiện tại, trạng thái đã thanh toán và các thông báo xác nhận. Hình 4.2 dùng đơn mẫu có một lần thử thất bại và một lần thử thành công.

---
## 4.3. Quản trị cửa hàng

Quản trị viên quản lý sản phẩm, kho, đơn hàng và đánh giá. Với mỗi mã ưu đãi, quản trị viên có thể giữ mã riêng hoặc công khai dưới dạng Flash Sale hay combo. Bảng tổng quan hiển thị doanh thu, tỷ lệ giỏ hàng chuyển thành đơn và năm sản phẩm bán chạy nhất. Mỗi giỏ được tính từ lần thêm hàng đầu tiên đến khi khách đặt đơn hoặc bỏ hết hàng.

@figure quan-tri-don-daisy.png Hình 4.3. Giao diện quản trị Daisy với một đơn COD đã giao

Hình 4.2 và Hình 4.3 minh họa luồng xử lý đơn với dữ liệu mô phỏng ở phiên bản trước. Kết quả kiểm thử thanh toán và quản trị đơn được trình bày trong phần thực nghiệm Phase 06 [4].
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

---
## 4.6. Xếp hạng, ưu đãi và chuyển đổi giỏ hàng

**Xếp hạng theo lượt xem.** Khi khách mở trang chi tiết, API ghi thêm một lượt xem trong ngày UTC và một sự kiện product.viewed vào cùng giao dịch PostgreSQL. Worker nhận sự kiện qua RabbitMQ và cập nhật Redis bằng tổng lượt xem trong ngày. Nếu tổng mới là 12 nhưng bản tin cũ mang giá trị 10 đến sau, Redis vẫn giữ 12. Nhờ vậy, việc chuyển lại bản tin không làm tăng sai thứ hạng [28].

**Diễn giải thứ hạng.** Mục Xu hướng cộng lượt mở trang trong ngày hiện tại và sáu ngày trước đó. Một người có thể mở lại cùng sản phẩm nhiều lần. Mục Bán chạy cộng số lượng trong các đơn tạo trong 30 ngày gần nhất, đã giao và đã thanh toán. Vì vậy, một chiếc ghế được xem nhiều vẫn có thể vắng mặt trong danh sách bán chạy.

**Ví dụ tính tiền.** Giả sử khách mua một bàn giá 1.500.000 đồng và một đèn giá 500.000 đồng. Với mã combo giảm 10% còn hiệu lực, đủ lượt và đạt mức mua tối thiểu, tiền giảm là 200.000 đồng. Phí giao hàng 30.000 đồng được cộng sau khi giảm, nên khách trả 1.830.000 đồng. Nếu khách chỉ mua hai chiếc đèn cùng mã sản phẩm, giỏ chỉ có một loại hàng và mã combo bị từ chối.

**Cách tính tỷ lệ chuyển đổi.** Hệ thống mở một phiên giỏ khi khách thêm hàng và đóng phiên khi khách tạo đơn hoặc bỏ hết hàng. Báo cáo chọn các phiên theo ngày bắt đầu. Tử số là số phiên đã gắn với đơn hàng, mẫu số là tổng số phiên bắt đầu trong kỳ. Ví dụ, 12 trong 40 phiên đã tạo đơn tương ứng 30%. Khi chưa có phiên nào, bảng tổng quan hiển thị dấu gạch ngang.

**Giới hạn khi so sánh.** Một giỏ mở cuối tháng có thể tạo đơn vào tháng sau. Khi đó, tỷ lệ của tháng mở giỏ sẽ tăng nếu truy vấn lại. Đơn bị hủy sau khi tạo vẫn được tính là một lần chuyển đổi. Để đánh giá doanh thu, quản trị viên cần xem riêng các đơn đã giao và đã thanh toán.

---

## 4.7. Minh họa thao tác tìm và xem sản phẩm

### 4.7.1. Từ danh mục đến danh sách kết quả

@figure data/catalog/evidence/catalog-desktop.png Hình 4.6. Bộ lọc và thẻ sản phẩm trên màn hình máy tính

Từ trang cửa hàng, khách có thể bắt đầu bằng phòng sử dụng hoặc nhóm sản phẩm. Dãy hình thu nhỏ giúp nhận ra loại đồ nội thất trước khi đọc tên. Hàng bộ lọc bên dưới cho phép thu hẹp kết quả theo nhu cầu cụ thể.

Khi trình diễn, chọn một nhóm có nhiều sản phẩm, đặt giới hạn giá rồi đổi thứ tự sắp xếp. So sánh giá trên các thẻ với khoảng đã chọn. Mở một thẻ và quay lại để kiểm tra các điều kiện còn được giữ như mô tả ở mục 2.9.1.

> Minh chứng [28] • Lần kiểm tra giao diện ghi nhận 12 thẻ trên máy tính và không phát hiện tràn ngang ở kích thước di động đã thử. Con số 12 là số thẻ quan sát được trên trang, trong khi bộ dữ liệu có 154 sản phẩm.

---

### 4.7.2. Xem nhiều góc chụp trước khi thêm vào giỏ

@figure data/catalog/evidence/product-gallery.png Hình 4.7. Ảnh thứ hai của sản phẩm và vùng thông tin mua hàng

Hình 4.7 ghi lại trạng thái sau khi chọn ảnh thu nhỏ thứ hai. Khung ảnh lớn bên trái cho phép xem phần đệm và khung ghế. Tên, giá và khu vực mua hàng nằm bên phải để khách tiếp tục so sánh trong lúc chuyển ảnh.

**Điều kiện kiểm tra**

Chọn sản phẩm có ít nhất hai ảnh. Ghi lại tên và giá, chọn ảnh thứ hai rồi quay về ảnh đầu. Ảnh chính phải thay đổi theo lựa chọn trong khi sản phẩm đang xem vẫn giữ nguyên. Với sản phẩm chỉ có một ảnh, thao tác chuyển sang ảnh thứ hai không áp dụng.

**Liên hệ với thiết kế dữ liệu**

Mỗi ảnh thuộc một sản phẩm qua product_images.product_id. Thứ tự hiển thị được quản lý bằng sort_order. Khi khách đổi góc xem, mã sản phẩm dùng cho giỏ hàng không đổi. Thêm lại cùng sản phẩm vì thế vẫn phải tuân theo ràng buộc duy nhất của cặp giỏ và sản phẩm.

> Minh chứng [28] • Tệp browser-results.json ghi nhận thao tác mở ảnh thứ hai thành công và 301 ảnh đã được đối chiếu mã kiểm tra. Việc đối chiếu tệp và việc kiểm tra tương tác trên trình duyệt trả lời hai câu hỏi khác nhau.
