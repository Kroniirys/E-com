# CHƯƠNG 3. TRIỂN KHAI, KIỂM THỬ VÀ ĐÁNH GIÁ KẾT QUẢ

## 3.1. Cấu trúc mã nguồn và môi trường triển khai

Mã nguồn được chia theo trách nhiệm của giao diện, dịch vụ và công cụ vận hành. Ví dụ, để lần theo một lượt xem, bắt đầu từ ProductPage.tsx, tìm đường dẫn sản phẩm trong httpapi, sau đó đối chiếu RecordView trong mô-đun catalog với bộ nhận sự kiện trong worker.

@table Bảng 3.1. Cấu trúc mã nguồn và thành phần chạy

| Đường dẫn | Nội dung và cách sử dụng |
| viewer/src | Trang React, bộ lọc, giỏ hàng và lớp gọi API. Kiểu TypeScript được sinh từ was/api/openapi.yaml. |
| was/cmd | Điểm khởi chạy API, worker, công cụ cập nhật lược đồ và tạo dữ liệu mẫu. |
| was/internal | httpapi nhận yêu cầu. modules xử lý nghiệp vụ. worker phát và nhận sự kiện. |
| was/migrations | Sáu phiên bản lược đồ PostgreSQL. Phiên bản 6 bổ sung product_views và cart_sessions. |
| viewer/e2e và was/tests | Kịch bản trình duyệt và kiểm thử tích hợp API với các dịch vụ phụ thuộc. |
| monitoring và docker-compose.yml | Cấu hình thu thập chỉ số, mạng, dịch vụ, cổng và điều kiện sẵn sàng. |

Đóng gói và khởi động

Dockerfile phía WAS biên dịch các chương trình Go ở giai đoạn dựng rồi chuyển tệp thực thi sang ảnh Debian. Viewer dùng Node.js để tạo thư mục dist và dùng Nginx phục vụ nội dung tĩnh. Docker Compose chờ PostgreSQL sẵn sàng, chạy migrate rồi seed. API và worker sử dụng chung cơ sở dữ liệu và có điều kiện khởi động riêng như Hình 2.7.

Khi triển khai thử, tạo cấu hình cục bộ từ .env.example, đặt thông tin xác thực riêng và chạy docker compose up --build. Kiểm tra kết quả migrate và seed trước khi thử đăng nhập. Phép đo ở mục 3.11 sử dụng API chạy trực tiếp trên máy để tách chi phí Nginx khỏi độ trễ dịch vụ.

---

## 3.2. Cửa hàng và dữ liệu demo

Daisy gợi ý khi khách nhập tên hoặc mã sản phẩm. Khách có thể lọc theo phòng, danh mục, giá, đánh giá và tình trạng còn hàng. Mục Xu hướng xếp theo lượt mở trang chi tiết trong bảy ngày. Mục Bán chạy tính số lượng sản phẩm trong các đơn tạo trong 30 ngày gần nhất đã giao và đã thanh toán. Trình duyệt lưu danh sách yêu thích và lịch sử xem để khách dễ tìm lại sản phẩm.

@figure cua-hang-daisy.png Hình 3.1. Cửa hàng Daisy với dữ liệu catalog mẫu

Hình 3.1 ghi lại cửa hàng kết nối với API thử nghiệm. Bộ dữ liệu gồm 154 sản phẩm thuộc 14 danh mục và 301 ảnh từ Amazon Berkeley Objects (ABO), theo giấy phép CC BY 4.0 [7]. Giá, tồn kho và hai chương trình ưu đãi trong hình là dữ liệu mô phỏng.

---

## 3.3. Mua hàng và quản trị đơn

Khách có thể xem nhanh sản phẩm và mở giỏ hàng ngay trên trang danh mục. Khi đặt hàng, khách chọn địa chỉ, phương thức thanh toán và mã ưu đãi. Mã combo yêu cầu ít nhất hai sản phẩm khác nhau. Máy chủ kiểm tra lại giỏ hàng, hạn dùng và số lượt còn lại của mã trước khi tạo đơn.

@figure cart.png Hình 3.2. Giỏ hàng và xác nhận giao hàng trên môi trường thử

Trong Hình 3.2, một đèn bàn Halo giá 890.000 đồng cộng phí giao hàng 30.000 đồng cho tổng 920.000 đồng. Khách kiểm tra địa chỉ, chọn COD và xác nhận trước khi đặt. Ảnh chụp ngày 28/12 dùng tài khoản và địa chỉ thử nghiệm.

---

### Theo dõi đơn và thanh toán mô phỏng

@figure thanh-toan-mock-daisy.png Hình 3.3. Chi tiết đơn và lịch sử thanh toán mô phỏng trên Daisy

Giao diện đơn dùng nền kem và sắc vàng để làm rõ bước xử lý hiện tại, trạng thái đã thanh toán và các thông báo xác nhận. Hình 3.3 dùng đơn mẫu có một lần thử thất bại và một lần thử thành công.

Diễn giải lịch sử thanh toán

Khi lần thử đầu không thành công, khách cần xem lại trạng thái thanh toán trước khi thử tiếp. Lần sau sử dụng mã lần thử mới trên cùng khoản thanh toán. Việc giữ cả hai dòng lịch sử giúp quản trị viên phân biệt một lần thử lại với việc khách tạo thêm đơn.

Với phương thức trả khi nhận hàng, quy trình xác nhận do quản trị viên thực hiện. Lựa chọn COD ở Hình 3.2 và thanh toán mô phỏng ở Hình 3.3 thuộc hai tình huống minh họa riêng.

---

## 3.4. Quản trị cửa hàng

Quản trị viên quản lý sản phẩm, kho, đơn hàng và đánh giá. Với mỗi mã ưu đãi, quản trị viên có thể giữ mã riêng hoặc công khai dưới dạng Flash Sale hay combo. Bảng tổng quan hiển thị doanh thu, tỷ lệ giỏ hàng chuyển thành đơn và năm sản phẩm bán chạy nhất. Mỗi giỏ được tính từ lần thêm hàng đầu tiên đến khi khách đặt đơn hoặc bỏ hết hàng.

@figure quan-tri-don-daisy.png Hình 3.4. Giao diện quản trị Daisy với một đơn COD đã giao

Hình 3.3 và Hình 3.4 minh họa luồng xử lý đơn với dữ liệu mô phỏng ở phiên bản trước. Kết quả kiểm thử thanh toán và quản trị đơn được trình bày trong phần thực nghiệm Phase 06 [4].

---

## 3.5. Monitor và công cụ giả lập

Monitor dùng nền kem, thanh điều hướng nâu đậm và các thẻ vàng, mật ong, kem và nâu. Dải trạng thái API, PostgreSQL, Redis, Worker, Prometheus và RabbitMQ nằm trên các thẻ chỉ số. Trạng thái lỗi được nhấn bằng màu đỏ kèm nhãn. Quản trị viên chọn một trong bốn thẻ chính để xem biến động của lưu lượng, p95, tỷ lệ trúng cache hoặc tỷ lệ lỗi máy chủ. Biểu đồ lớn có trục giá trị và đơn vị. Số liệu bổ sung gồm kết nối cơ sở dữ liệu, outbox và trạng thái xử lý của worker [5].

@figure monitor-daisy.png Hình 3.5. Monitor Daisy khi trình diễn một dịch vụ chưa sẵn sàng

Ảnh Hình 3.5 dùng snapshot đo đã lưu và mô phỏng nhãn PostgreSQL chưa sẵn sàng để kiểm hiển thị. Trang trạng thái kết nối, tài liệu API và trang nguồn ảnh cũng dùng nhận diện Daisy. WAS hiển thị Daisy khi đọc tên mặc định cũ và giữ tên riêng đã cấu hình.

Bộ giả lập chuẩn bị nhóm người dùng, sản phẩm và tồn kho riêng trên cơ sở dữ liệu thử nghiệm. Smoke kiểm các kịch bản cố định. Continuous lặp các tương tác có nhịp, áp dụng giới hạn lượt tạo đơn và tiếp tục duyệt danh mục. Dữ liệu dùng để đo kết quả giả lập đã được lưu tách riêng với hình minh họa [6].

---

## 3.6. Thông báo của khách hàng

Trang thông báo giúp khách xem các cập nhật sau khi đặt hàng, như đơn đã được xác nhận hoặc đã chuyển sang giao hàng. Hình 3.6 thể hiện một thông báo chưa đọc được đánh dấu bằng chấm và viền vàng. Người dùng có thể mở chi tiết đơn từ thông báo và đánh dấu đã đọc ngay tại danh sách.

@figure thong-bao-daisy.png Hình 3.6. Trang thông báo Daisy với trạng thái chưa đọc và đã đọc

Hình được chụp từ Viewer hiện tại với dữ liệu minh họa. Việc tạo thông báo qua worker và lưu trạng thái đã đọc được đối chiếu với minh chứng kiểm thử [4], [6].

---

## 3.7. Xếp hạng, ưu đãi và chuyển đổi giỏ hàng

Xếp hạng theo lượt xem. Khi khách mở trang chi tiết, API ghi thêm một lượt xem trong ngày UTC và một sự kiện product.viewed vào cùng giao dịch PostgreSQL. Worker nhận sự kiện qua RabbitMQ và cập nhật Redis bằng tổng lượt xem trong ngày. Nếu tổng mới là 12 nhưng bản tin cũ mang giá trị 10 đến sau, Redis vẫn giữ 12. Nhờ vậy, việc chuyển lại bản tin không làm tăng sai thứ hạng [28].

Diễn giải thứ hạng. Mục Xu hướng cộng lượt mở trang trong ngày hiện tại và sáu ngày trước đó. Một người có thể mở lại cùng sản phẩm nhiều lần. Mục Bán chạy cộng số lượng trong các đơn tạo trong 30 ngày gần nhất, đã giao và đã thanh toán. Vì vậy, một chiếc ghế được xem nhiều vẫn có thể vắng mặt trong danh sách bán chạy.

Ví dụ tính tiền. Giả sử khách mua một bàn giá 1.500.000 đồng và một đèn giá 500.000 đồng. Với mã combo giảm 10% còn hiệu lực, đủ lượt và đạt mức mua tối thiểu, tiền giảm là 200.000 đồng. Phí giao hàng 30.000 đồng được cộng sau khi giảm, nên khách trả 1.830.000 đồng. Nếu khách chỉ mua hai chiếc đèn cùng mã sản phẩm, giỏ chỉ có một loại hàng và mã combo bị từ chối.

Cách tính tỷ lệ chuyển đổi. Hệ thống mở một phiên giỏ khi khách thêm hàng và đóng phiên khi khách tạo đơn hoặc bỏ hết hàng. Báo cáo chọn các phiên theo ngày bắt đầu. Tử số là số phiên đã gắn với đơn hàng, mẫu số là tổng số phiên bắt đầu trong kỳ. Ví dụ, 12 trong 40 phiên đã tạo đơn tương ứng 30%. Khi chưa có phiên nào, bảng tổng quan hiển thị dấu gạch ngang.

Giới hạn khi so sánh. Một giỏ mở cuối tháng có thể tạo đơn vào tháng sau. Khi đó, tỷ lệ của tháng mở giỏ sẽ tăng nếu truy vấn lại. Đơn bị hủy sau khi tạo vẫn được tính là một lần chuyển đổi. Để đánh giá doanh thu, quản trị viên cần xem riêng các đơn đã giao và đã thanh toán.

---

## 3.8. Minh họa thao tác tìm và xem sản phẩm

### 3.8.1. Từ danh mục đến danh sách kết quả

@figure data/catalog/evidence/catalog-desktop.png Hình 3.7. Bộ lọc và thẻ sản phẩm trên màn hình máy tính

Từ trang cửa hàng, khách có thể bắt đầu bằng phòng sử dụng hoặc nhóm sản phẩm. Dãy hình thu nhỏ giúp nhận ra loại đồ nội thất trước khi đọc tên. Hàng bộ lọc bên dưới cho phép thu hẹp kết quả theo nhu cầu cụ thể.

Khi trình diễn, chọn một nhóm có nhiều sản phẩm, đặt giới hạn giá rồi đổi thứ tự sắp xếp. So sánh giá trên các thẻ với khoảng đã chọn. Mở một thẻ và quay lại để kiểm tra các điều kiện còn được giữ.

Minh chứng [28] • Lần kiểm tra giao diện ghi nhận 12 thẻ trên máy tính và không phát hiện tràn ngang ở kích thước di động đã thử. Con số 12 là số thẻ quan sát được trên trang, trong khi bộ dữ liệu có 154 sản phẩm.

---

### 3.8.2. Xem nhiều góc chụp trước khi thêm vào giỏ

@figure data/catalog/evidence/product-gallery.png Hình 3.8. Ảnh thứ hai của sản phẩm và vùng thông tin mua hàng

Hình 3.8 ghi lại trạng thái sau khi chọn ảnh thu nhỏ thứ hai. Khung ảnh lớn bên trái cho phép xem phần đệm và khung ghế. Tên, giá và khu vực mua hàng nằm bên phải để khách tiếp tục so sánh trong lúc chuyển ảnh.

Điều kiện kiểm tra

Chọn sản phẩm có ít nhất hai ảnh. Ghi lại tên và giá, chọn ảnh thứ hai rồi quay về ảnh đầu. Ảnh chính phải thay đổi theo lựa chọn trong khi sản phẩm đang xem vẫn giữ nguyên. Với sản phẩm chỉ có một ảnh, thao tác chuyển sang ảnh thứ hai không áp dụng.

Liên hệ với thiết kế dữ liệu

Mỗi ảnh thuộc một sản phẩm qua product_images.product_id. Thứ tự hiển thị được quản lý bằng sort_order. Khi khách đổi góc xem, mã sản phẩm dùng cho giỏ hàng không đổi. Thêm lại cùng sản phẩm vì thế vẫn phải tuân theo ràng buộc duy nhất của cặp giỏ và sản phẩm.

Minh chứng [28] • Tệp browser-results.json ghi nhận thao tác mở ảnh thứ hai thành công và 301 ảnh đã được đối chiếu mã kiểm tra. Việc đối chiếu tệp và việc kiểm tra tương tác trên trình duyệt trả lời hai câu hỏi khác nhau.

---

## 3.9. Phương pháp kiểm thử

Kiểm thử đơn vị tập trung vào quy tắc tính tiền, trạng thái và xử lý dữ liệu. Kiểm thử tích hợp kiểm giao dịch và tương tác với PostgreSQL, Redis và broker. Kiểm thử trình duyệt đi qua các thao tác của khách và quản trị viên. Kiểm thử trên Docker bổ sung tình huống chạy lại, phục hồi dịch vụ, lưu trạng thái và chuyển tiếp yêu cầu qua Nginx [4].

@table Bảng 3.2. Ca kiểm thử đại diện và bằng chứng

| Ca thử | Điều kiện nghiệm thu | Kết quả ghi nhận |
| Phân quyền và sở hữu | Customer bị từ chối tại API Admin, tài nguyên riêng được kiểm tra chủ sở hữu. | Đạt trong kiểm thử tích hợp và nhóm negative [4], [6]. |
| Gửi checkout lặp | Gửi cùng yêu cầu vẫn chỉ có một đơn và một lần trừ kho. | Đạt trên lượt tích hợp và smoke [4], [6]. |
| Hủy đơn và thiếu hàng | Hủy hợp lệ hoàn kho một lần. Khi thiếu hàng không ghi một phần đơn. | Đạt trong kiểm thử kho, rollback và smoke [4], [6]. |
| Thử lại thanh toán | Lượt thất bại vẫn cho phép thử lại. Lượt thành công xác nhận đơn. | Đạt trong smoke mô phỏng [6]. |
| Review và thông báo | Review đủ điều kiện sau giao. Thông báo xử lý và đọc theo tài khoản. | Đạt theo hồi quy nghiệp vụ và smoke [4], [6]. |
| Monitor thiếu nguồn | Hiện cảnh báo thiếu mẫu và phục hồi cập nhật khi nguồn trở lại. | Đạt ở lượt kiểm monitor local [5]. |

Các ca thử trên mô tả tiêu chí kiểm chứng [4], [6]. Mục 3.12 tổng hợp kết quả chức năng ngày 18/12. Phép đo k6 ngày 28/12 dùng cùng mã nguồn ứng dụng và tập trung riêng vào thao tác xem chi tiết [29].

---

### 3.9.1. Đối chiếu ca sử dụng với minh chứng

Không phải mọi ảnh giao diện đều chứng minh được trạng thái dữ liệu bên dưới. Các nhóm kiểm tra sau chỉ rõ thao tác, bằng chứng cần đọc và giới hạn của từng kết quả.

UC01 · Tìm kiếm và xem chi tiết

Từ trang cửa hàng, mở cùng một sản phẩm ở hai chế độ ghi lượt xem. Kiểm tra mã sản phẩm trong phản hồi rồi so sánh bộ đếm theo ngày. Hình 3.7 và 3.8 cho thấy giao diện. Bảng 3.4 đo riêng tác động tới hệ thống.

UC02–UC03 · Giỏ hàng và đơn

Ca TestDiscovery kiểm tra mã combo khi giỏ có một và hai loại sản phẩm. Khi gửi lại yêu cầu cùng khóa, cần đối chiếu số đơn và số phiên giỏ chuyển đổi. Hình 3.2 chỉ ghi lại thời điểm trước khi nhấn đặt hàng.

UC04 và UC07 · Thanh toán và xử lý đơn

Đối chiếu trạng thái của lần thử với trạng thái thanh toán và lịch sử đơn. Một lần thử thất bại vẫn có thể xuất hiện bên cạnh lần thành công. Dữ liệu mô phỏng tại Hình 3.3 chưa phản ánh việc đối soát với ngân hàng.

UC05 và UC08 · Đánh giá và kiểm duyệt

Đối chiếu người mua với đơn đã giao. Khi bài bị ẩn, kiểm tra đồng thời danh sách công khai và điểm trung bình. Ví dụ hai mức điểm ở mục 2.11 là tình huống minh họa quy tắc, không phải số liệu khảo sát người mua.

UC06 và UC09 · Kho và giám sát

Truy nguyên biến động tồn kho theo mã tham chiếu. Với màn hình giám sát, phân biệt dịch vụ chưa sẵn sàng và trường hợp nguồn đo chưa trả mẫu. Hình 3.5 dùng trạng thái mô phỏng. Hình 3.10 được dựng từ mẫu PostgreSQL trong lần đo thực tế.

---

## 3.10. Kiểm thử bằng bộ giả lập

@table Bảng 3.3. Kết quả trên Docker test ngày 01/12/2026

| Chế độ | Kết quả ghi nhận |
| Smoke hỗn hợp | 10 lượt kịch bản đạt, 131 request, 6 đơn, 8 phản hồi lỗi đúng dự kiến và 0 lỗi kịch bản ngoài dự kiến. |
| Continuous, lượt cuối | 300 request, 4 lượt giữ chỗ tạo đơn, 2 chuỗi bị ngắt khi hết thời lượng và 0 lỗi kịch bản ngoài dự kiến. |
| Đối chiếu sau các lượt | 32 đơn gồm 20 giao thành công và 12 đơn hủy. Kho khớp nhật ký. Có 144 thông báo, 32 thông báo đã đọc. |

Smoke bao gồm duyệt catalog, COD và hủy, COD và giao, thử lại thanh toán mô phỏng và lỗi đầu vào hoặc phân quyền có chủ đích. Continuous kết thúc theo thời lượng hoặc tín hiệu dừng. Báo cáo đếm riêng chuỗi chưa hoàn thành. Giới hạn tạo đơn đếm lượt bắt đầu, vì vậy khi dừng giữa chừng cần đối chiếu cơ sở dữ liệu để biết số đơn đã ghi [6].

@figure phan-bo-don-gia-lap.png Hình 3.9. Phân bố 32 đơn sau các lượt chạy giả lập [6]

---

## 3.11. Đo hiệu năng luồng xem sản phẩm bằng k6

Ngày 28/12/2026, nhóm đo trên phiên bản a116921 ngày 18/12. Đối chiếu Git cho thấy was, viewer và docker-compose.yml không thay đổi giữa phiên bản này và bản dùng để đo. Môi trường gồm PostgreSQL 17, Redis 7.4 và RabbitMQ 4.1 chạy bằng Docker Compose riêng. API và một worker chạy bằng Go trên cùng máy với bộ phát tải k6 [29].

Thiết kế thí nghiệm

Mỗi mức tải có hai lượt 20 giây theo mô hình constant-arrival-rate. Kịch bản gọi trực tiếp GET /api/v1/products/{id} cho cùng một ghế Nordic trong dữ liệu mẫu. Lượt đầu dùng view=false, lượt sau dùng view=true. Trước mỗi lượt, một yêu cầu đọc làm ấm bộ đệm. Kịch bản kiểm tra cả mã HTTP 200 và mã sản phẩm, với 30 người dùng ảo cấp trước và tối đa 100.

@table Bảng 3.4. Thời gian phản hồi và đối chiếu lượt xem ngày 28/12 [29]

| Tải (yêu cầu/s) | Ghi lượt | Số yêu cầu | p50 (ms) | p95 (ms) | Lượt ghi | Chờ phát¹ |
| 50 | Tắt | 1.001 | 0,53 | 0,88 | 0 | 0 |
| 50 | Bật | 1.000 | 1,79 | 5,54 | 1.000 | 5 |
| 250 | Tắt | 5.000 | 0,32 | 0,62 | 0 | 0 |
| 250 | Bật | 5.001 | 1,16 | 1,80 | 5.001 | 24 |
| 750 | Tắt | 15.001 | 0,28 | 0,49 | 0 | 0 |
| 750 | Bật | 15.000 | 1,14 | 2,04 | 15.000 | 7.289 |

¹ Cột cuối là số lớn nhất quan sát được khi lấy mẫu khoảng một giây một lần trên outbox_events của sản phẩm, với loại product.viewed và published_at còn trống. Đây là số bản ghi chờ đánh dấu phát thành công tại PostgreSQL. Độ dài hàng đợi trong RabbitMQ cần đo riêng.

Cả 42.003 yêu cầu đều trả đúng sản phẩm. Ba lượt bật ghi tạo thêm 21.001 lượt xem và cùng số sự kiện. Điểm Redis cuối mỗi lượt bật lần lượt là 1.000, 6.001 và 21.001. Các tổng khớp nhau cho thấy bộ đếm đã bắt kịp ở thời điểm kiểm tra. Vì Redis lưu tổng lớn nhất, kết quả này chưa chứng minh từng bản tin đều được xử lý đúng một lần.

---

### Phân tích điểm nghẽn trên luồng xem sản phẩm

@figure pending.png Hình 3.10. Số sự kiện chờ phát ở mức 750 yêu cầu/giây [29]

Ở mức 750 yêu cầu/giây, p95 tăng từ 0,49 ms lên 2,04 ms khi bật ghi. Trong cùng lượt, số sự kiện chưa được đánh dấu đã phát tăng đến 7.289. Tại mẫu đầu tiên ghi đủ 15.000 lượt mới, gần một nửa số sự kiện của lượt đo vẫn đang chờ. API trả phản hồi nhanh trong khi khâu chuyển sự kiện không theo kịp tốc độ ghi.

Mẫu đạt đỉnh được ghi lúc 07:23:37,382 UTC. Mẫu đầu tiên trở về 0 lúc 07:23:57,716 UTC, cách khoảng 20,3 giây. Tốc độ giảm ròng tương ứng khoảng 358 sự kiện/giây sau khi dừng tải. Đây là tốc độ quan sát khi xử lý phần tồn, không phải thông lượng tối đa của RabbitMQ.

Diễn giải và giới hạn

Ở mức 50 yêu cầu/giây, p95 khi bật ghi cao hơn hai mức sau. Mỗi cấu hình chỉ chạy một lần, theo thứ tự cố định trên máy dùng chung. Chưa đủ căn cứ để quy chênh lệch này cho một thành phần cụ thể. Kịch bản tập trung vào một sản phẩm nhằm tạo cạnh tranh trên cùng dòng dữ liệu. Cần đo thêm nhiều sản phẩm, tải kéo dài và lưu lượng đặt đơn xen kẽ trước khi ước tính năng lực vận hành.

Kết quả ngày 30/11 [8] thuộc phiên bản trước khi bổ sung ghi lượt xem. Các số đo đó chỉ có giá trị lịch sử và không được dùng làm nhóm đối chứng cho Bảng 3.4.

---

## 3.12. Kiểm chứng các chức năng bổ sung

Ngày 18/12/2026, nhóm kiểm thử chạy API và worker trên môi trường cục bộ với PostgreSQL, Redis và RabbitMQ. Mỗi lượt kiểm thử tích hợp sử dụng lược đồ riêng. Trình duyệt Chromium thực hiện các thao tác mua hàng và quản trị qua giao diện. Bảng 3.5 tổng hợp kết quả theo từng loại bằng chứng [28].

@table Bảng 3.5. Kết quả kiểm thử ngày 18/12/2026

| Phạm vi | Nội dung đối chiếu | Kết quả |
| Danh mục | So sánh mã sản phẩm, giá và đường dẫn ảnh với dữ liệu nguồn. Kiểm tra mã băm SHA-256 của từng ảnh. | 154 sản phẩm, 14 danh mục và 301 ảnh khớp dữ liệu mẫu. |
| Giao diện | Kiểm tra bộ lọc trên URL, thư viện ảnh, phiên đăng nhập và cách xử lý lỗi. | 23/23 ca đạt trong 8 tệp kiểm thử. |
| Tích hợp | Kiểm tra giao dịch, quyền truy cập, giỏ hàng, mã ưu đãi, xếp hạng và xử lý sự kiện. | 47/47 ca đạt trên các dịch vụ thử nghiệm. |
| Trình duyệt | Thử đăng nhập, mua hàng, thanh toán mô phỏng, quản trị và đọc thông báo. | 7/7 ca đạt trong 6 tệp Playwright. |

Kiểm tra yêu cầu lặp. Ca TestDiscovery tạo giỏ có một sản phẩm và thử mã combo. Máy chủ từ chối mã. Sau khi thêm sản phẩm thứ hai, phép tính thử trả về mức giảm dương. Ca thử gửi hai lần cùng yêu cầu đặt hàng với một khóa lũy đẳng. Bảng tổng quan ghi nhận một phiên giỏ và một lượt chuyển đổi.

Kiểm tra xếp hạng. Hai sản phẩm lần lượt có tổng lượt xem là 3 và 2. Worker nhận tiếp giá trị cũ là 1 cho sản phẩm đầu và nhận lại giá trị 2 cho sản phẩm sau. Kết quả vẫn có hai sản phẩm, sản phẩm đầu giữ vị trí cao nhất. Ca thử kiểm tra thứ tự khi bản tin cũ hoặc trùng lặp đến sau.

Các phép thử dùng giá và tồn kho mô phỏng. Kết quả xác nhận hành vi của phần mềm trong các tình huống đã chạy. Hiệu quả kinh doanh của mã giảm giá và chất lượng gợi ý cần được đánh giá bằng dữ liệu hành vi thực tế.

---

## 3.13. Hạn chế và hướng phát triển

Khôi phục yêu cầu khi đóng thẻ hoặc đổi thiết bị

Viewer lưu khóa lũy đẳng trong sessionStorage. Nếu thẻ bị đóng sau khi máy chủ ghi đơn nhưng trước khi trả phản hồi, khách có thể mất khóa. Ở thiết bị khác, cùng nội dung mua với khóa mới có thể được hiểu là giao dịch mới.

Đề xuất tạo mã phiên xác nhận trên máy chủ, gắn với người dùng, phiên bản giỏ và báo giá. Khi khách quay lại, tra cứu đơn theo mã phiên trước khi cho phép xác nhận tiếp. Kiểm thử bằng cách ngắt kết nối sau khi ghi đơn, mở thiết bị khác rồi đối chiếu số đơn và biến động kho.

Tồn đọng sự kiện khi tải tăng

Hình 3.10 cho thấy một worker chưa phát kịp sự kiện ở mức tải cao nhất đã thử. Nếu các lượt xem chiếm phần lớn công việc, thông báo về đơn có nguy cơ bị chậm. Phép đo hiện tại chưa đo độ trễ riêng của thông báo đơn.

Ưu tiên đo tuổi sự kiện theo loại, thời gian chờ phát và thời gian chờ xác nhận tại broker. Thử tách bộ phát sự kiện lượt xem khỏi sự kiện đơn, sau đó tăng từng mức số worker. So sánh trên cùng tải hỗn hợp và kiểm tra lại tổng lượt xem, độ trễ thông báo cùng mức sử dụng kết nối PostgreSQL.

Thanh toán và đối soát

Phương thức Mock cho phép kiểm tra trạng thái thành công hoặc thất bại. Mô phỏng chưa kiểm chứng tình huống ngân hàng đã trừ tiền nhưng phản hồi đến muộn, bị lặp hoặc không đến.

Tích hợp môi trường thử của nhà cung cấp, xác thực thông báo giao dịch, đối chiếu mã đơn, số tiền và tiền tệ. Lưu mã giao dịch duy nhất, bổ sung trạng thái chờ đối soát và quy trình hoàn tiền. Thử gửi lặp kết quả, đảo thứ tự thông báo và kiểm tra rằng mỗi giao dịch chỉ được ghi nhận một lần.
