# CHƯƠNG 3. TRIỂN KHAI, KIỂM THỬ VÀ ĐÁNH GIÁ KẾT QUẢ

## 3.1. Cấu trúc mã nguồn và môi trường triển khai

Mã nguồn được chia theo trách nhiệm của giao diện, dịch vụ và công cụ vận hành. Ví dụ, để lần theo một lượt xem, bắt đầu từ ProductPage.tsx, tìm đường dẫn sản phẩm trong httpapi, sau đó đối chiếu RecordView trong mô-đun catalog với bộ nhận sự kiện trong worker.

@table Bảng 3.1. Cấu trúc mã nguồn và thành phần chạy

| Đường dẫn | Nội dung và cách sử dụng |
| --- | --- |
| viewer/src | Trang React, bộ lọc, giỏ hàng và lớp gọi API. Kiểu TypeScript được sinh từ was/api/openapi.yaml. |
| was/cmd | Điểm khởi chạy API, worker, công cụ cập nhật lược đồ và tạo dữ liệu mẫu. |
| was/internal | httpapi nhận yêu cầu. modules xử lý nghiệp vụ. worker phát và nhận sự kiện. |
| was/migrations | Sáu phiên bản lược đồ PostgreSQL. Phiên bản 6 bổ sung product_views và cart_sessions. |
| viewer/e2e và was/tests | Kịch bản trình duyệt và kiểm thử tích hợp API với các dịch vụ phụ thuộc. |
| monitoring và docker-compose.yml | Cấu hình thu thập chỉ số, mạng, dịch vụ, cổng và điều kiện sẵn sàng. |

Đóng gói và khởi động

WAS dùng Cobra cho các lệnh và Viper để đọc cấu hình [3], [23]. Dockerfile biên dịch chương trình Go rồi chuyển tệp thực thi sang Debian. Giao diện dùng Tailwind CSS, được Vite đóng gói vào dist và phục vụ qua Nginx [15], [16], [22]. Compose chạy migrate trước seed rồi mới khởi động API và worker.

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

Theo dõi đơn và thanh toán mô phỏng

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

Ảnh Hình 3.5 dùng snapshot đo đã lưu và mô phỏng nhãn PostgreSQL chưa sẵn sàng để kiểm hiển thị. Trang trạng thái kết nối, tài liệu API và trang nguồn ảnh cũng dùng nhận diện Daisy. WAS hiển thị Daisy khi đọc tên mặc định cũ và giữ tên riêng đã cấu hình. Khi cần phân tích nguyên nhân, có thể dùng pprof để xem phần xử lý tiêu tốn thời gian CPU [25].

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

### 3.8.3. Tài khoản và địa chỉ giao hàng

@figure register.png,login.png,addresses.png Hình 3.9. Đăng ký, đăng nhập và quản lý địa chỉ [27]

Sau khi đăng nhập, người mua có thể lưu địa chỉ nhận hàng trong hồ sơ. Địa chỉ mặc định giúp rút ngắn bước xác nhận khi mua lần tiếp theo. Khách vẫn cần kiểm tra tên, số điện thoại và nơi nhận trước khi tạo đơn.

Khi khách sửa địa chỉ, các đơn đã đặt vẫn cần giữ thông tin giao nhận cũ. Daisy lưu bản sao địa chỉ trong đơn. Có thể kiểm tra bằng cách sửa hồ sơ, mở lại đơn trước và đối chiếu với địa chỉ hiển thị trên giỏ mới.

---

### 3.8.4. Đối chiếu mã giảm giá và ưu đãi combo

@figure discount.png,combo.png Hình 3.10. Ưu đãi cho một sản phẩm và cho giỏ combo [27]

Với mã DAISY10, đèn giá 890.000 đồng được giảm 89.000 đồng. Cộng phí vận chuyển 30.000 đồng, khách trả 831.000 đồng. Với COMBO10, giỏ có thêm ghế giá 1.490.000 đồng. Tiền hàng là 2.380.000 đồng, tiền giảm là 238.000 đồng và tổng phải trả là 2.172.000 đồng. Cả hai ví dụ đều tính giảm trên tiền hàng.

---

### 3.8.5. Quản lý sản phẩm và kiểm tra tồn kho

@figure products.png,inventory.png Hình 3.11. Danh sách sản phẩm và màn hình điều chỉnh tồn [27]

Người quản trị dùng mã SKU để đối chiếu cùng một mặt hàng ở hai màn hình. Trạng thái đang bán cho biết cửa hàng cho phép hiển thị sản phẩm. Cột tồn kho trả lời câu hỏi còn bao nhiêu chiếc có thể bán. Ví dụ, đèn treo Luna đang bán nhưng tồn bằng 0 nên chưa thể đáp ứng một đơn mới.

Khi nhập kho, cần kiểm tra cả số lượng mới và bản ghi điều chỉnh. Nếu chọn nhầm sản phẩm, lịch sử phải cho phép tra cứu người thực hiện, thời điểm và lý do thay đổi.

---

### 3.8.6. Đánh giá sau mua và kết quả kinh doanh

@figure review.png,moderation.png,dashboard.png Hình 3.12. Đánh giá, kiểm duyệt và tổng quan cửa hàng [27]

Sau khi quản trị viên chuyển đơn sang trạng thái đã giao, khách gửi nhận xét cho đèn bàn Halo. Quản trị viên nhập lý do và ẩn bài. Trong lượt thử, nội dung này không còn xuất hiện trên trang công khai sau thao tác kiểm duyệt.

Tổng quan hiển thị một đơn đã giao và đã thanh toán với số tiền 831.000 đồng, khớp ví dụ DAISY10. Tỷ lệ chuyển đổi 100% ở đây chỉ phản ánh một phiên giỏ tạo thành một đơn. Mẫu nhỏ này dùng để đối chiếu công thức, không đại diện cho hiệu quả kinh doanh.

---

## 3.9. Phương pháp kiểm thử

Kiểm thử đơn vị tập trung vào quy tắc tính tiền, trạng thái và xử lý dữ liệu. Kiểm thử tích hợp kiểm giao dịch và tương tác với PostgreSQL, Redis và broker. Kiểm thử trình duyệt đi qua các thao tác của khách và quản trị viên. Kiểm thử trên Docker bổ sung tình huống chạy lại, phục hồi dịch vụ, lưu trạng thái và chuyển tiếp yêu cầu qua Nginx [4].

@table Bảng 3.2. Ma trận truy vết ca sử dụng và bằng chứng

| Mã | Tiêu chí đối chiếu | Minh chứng và phạm vi |
| --- | --- | --- |
| UC01 | Mở đúng sản phẩm và kiểm tra số lượt ghi. | Ảnh bộ lọc, thư viện ảnh và tệp browser-results.json [28]. Số lượt ghi được đo riêng [29]. |
| UC02 | Thay đổi dòng giỏ và tính lại số tiền. | Đối chiếu hai giỏ ở Hình 3.10 với điều kiện mã trong TestDiscovery [28]. |
| UC03 | Gửi lại cùng khóa không tạo thêm đơn. | TestDiscovery kiểm tra phiên giỏ. Đối chiếu số đơn và biến động kho trong kiểm thử tích hợp [4], [28]. |
| UC04 | Một lần thử lỗi vẫn cho phép thử lại khi đủ điều kiện. | Hình 3.3 và kịch bản thanh toán mô phỏng [6]. Chưa thử với tài khoản ngân hàng. |
| UC05 | Người mua gửi đánh giá sau giao hàng. | Kịch bản trên trình duyệt và ảnh bài đánh giá tại Hình 3.12 [27]. |
| UC06 | Có thể truy nguyên thay đổi số lượng. | Hình 3.11 cho thấy số tồn. Đối chiếu lịch sử và hoàn tác trong kiểm thử kho [4]. |
| UC07 | Cập nhật trạng thái đúng thứ tự. | Lượt thử COD từ xác nhận đến đã giao. Kiểm tra lại tổng đã thanh toán [27]. |
| UC08 | Ẩn bài làm thay đổi danh sách công khai. | Kịch bản kiểm duyệt mở lại trang sản phẩm sau khi ẩn và kiểm tra nội dung [27]. |
| UC09 | Phân biệt thiếu dữ liệu với giá trị 0. | Trạng thái mô phỏng ở Hình 3.5 và kiểm tra phục hồi nguồn đo [5]. |

Ảnh chụp chứng minh trạng thái hiển thị tại thời điểm thao tác. Với yêu cầu về tính nhất quán, cần thêm dữ liệu đối chiếu độc lập từ máy chủ. Các kết quả được ghi theo phiên bản và thời điểm chạy ở mục 3.11 và 3.12.

---

## 3.10. Kiểm thử bằng bộ giả lập

@table Bảng 3.3. Kết quả trên Docker test ngày 01/12/2026

| Chế độ | Kết quả ghi nhận |
| --- | --- |
| Smoke hỗn hợp | 10 lượt kịch bản đạt, 131 request, 6 đơn, 8 phản hồi lỗi đúng dự kiến và 0 lỗi kịch bản ngoài dự kiến. |
| Continuous, lượt cuối | 300 request, 4 lượt giữ chỗ tạo đơn, 2 chuỗi bị ngắt khi hết thời lượng và 0 lỗi kịch bản ngoài dự kiến. |
| Đối chiếu sau các lượt | 32 đơn gồm 20 giao thành công và 12 đơn hủy. Kho khớp nhật ký. Có 144 thông báo, 32 thông báo đã đọc. |

Smoke bao gồm duyệt catalog, COD và hủy, COD và giao, thử lại thanh toán mô phỏng và lỗi đầu vào hoặc phân quyền có chủ đích. Continuous kết thúc theo thời lượng hoặc tín hiệu dừng. Báo cáo đếm riêng chuỗi chưa hoàn thành. Giới hạn tạo đơn đếm lượt bắt đầu, vì vậy khi dừng giữa chừng cần đối chiếu cơ sở dữ liệu để biết số đơn đã ghi [6].

@figure phan-bo-don-gia-lap.png Hình 3.13. Phân bố 32 đơn sau các lượt chạy giả lập [6]

---

## 3.11. Đánh giá khả năng đáp ứng khi nhiều khách cùng truy cập

Khi khách mở một sản phẩm, Daisy vừa trả về giá và hình ảnh, vừa ghi nhận lượt xem cho mục Xu hướng. Phép thử đặt ra hai câu hỏi. Việc ghi thêm dữ liệu làm khách chờ lâu hơn bao nhiêu? Một lần mở trang thành công có luôn được tính vào bảng xếp hạng không?

Thời gian chờ khi xem sản phẩm

Nhóm dùng k6 mở cùng một sản phẩm trên phiên bản ngày 18/12/2026. Mỗi mức tải được chạy ba lần, mỗi lần 60 giây cho từng chế độ. Bảng dưới trình bày trung vị của ba giá trị p95. Trong một lần đo, khoảng 95% yêu cầu hoàn tất trong thời gian không vượt quá p95 [26].

@table Bảng 3.4. Thời gian phản hồi khi mở chi tiết sản phẩm

| Yêu cầu mỗi giây | Không ghi lượt xem | Có ghi lượt xem |
| --- | --- | --- |
| 50 | 2,16 ms | 3,59 ms |
| 250 | 2,10 ms | 3,60 ms |
| 750 | 2,41 ms | 37,87 ms |

Ở hai mức tải đầu, chênh lệch khoảng 1,5 ms. Khi nhiều lượt xem cùng tập trung vào một sản phẩm ở mức cao nhất, chênh lệch tăng lên khoảng 35,46 ms. Đây là thời gian phản hồi của API trên máy thử. Thời gian tải ảnh và hiển thị trên thiết bị của khách chưa được tính.

Ảnh hưởng đến cửa hàng

Trong chín lượt thử kết hợp xem và đặt hàng, số đơn ghi trong cơ sở dữ liệu khớp với 519 lần đặt thành công. Tuy nhiên, trong 351.938 lần xem trả đúng sản phẩm, bộ đếm chỉ tăng 342.031 lượt. Khoảng 2,81% lượt xem chưa được ghi. Nếu chênh lệch tập trung ở một nhóm sản phẩm, thứ tự mục Xu hướng có thể thay đổi.

Cửa hàng cần ưu tiên xác nhận đơn chính xác và theo dõi riêng độ đầy đủ của lượt xem. Các phép đo dùng dữ liệu mẫu trên máy dùng chung. Kịch bản, số liệu từng lần chạy và so sánh số tiến trình nền được lưu riêng [26]. Kết quả thăm dò 20 giây [29] không được gộp vào Bảng 3.4.

---

## 3.12. Kết quả chức năng và đối chiếu nghiệp vụ

### 3.12.1. Kết quả kiểm thử chức năng

Ngày 18/12/2026, nhóm kiểm thử chạy API và worker trên môi trường cục bộ với PostgreSQL, Redis và RabbitMQ. Mỗi lượt kiểm thử tích hợp sử dụng lược đồ riêng. Trình duyệt Chromium thực hiện các thao tác mua hàng và quản trị qua giao diện. Bảng 3.5 tổng hợp kết quả theo từng loại bằng chứng [28].

@table Bảng 3.5. Kết quả kiểm thử ngày 18/12/2026

| Phạm vi | Nội dung đối chiếu | Kết quả |
| --- | --- | --- |
| Danh mục | So sánh mã sản phẩm, giá và đường dẫn ảnh với dữ liệu nguồn. Kiểm tra mã băm SHA-256 của từng ảnh. | 154 sản phẩm, 14 danh mục và 301 ảnh khớp dữ liệu mẫu. |
| Giao diện | Kiểm tra bộ lọc trên URL, thư viện ảnh, phiên đăng nhập và cách xử lý lỗi. | 23/23 ca đạt trong 8 tệp kiểm thử. |
| Tích hợp | Kiểm tra giao dịch, quyền truy cập, giỏ hàng, mã ưu đãi, xếp hạng và xử lý sự kiện. | 47/47 ca đạt trên các dịch vụ thử nghiệm. |
| Trình duyệt | Thử đăng nhập, mua hàng, thanh toán mô phỏng, quản trị và đọc thông báo. | 7/7 ca đạt trong 6 tệp Playwright. |

Kiểm tra yêu cầu lặp. Ca TestDiscovery tạo giỏ có một sản phẩm và thử mã combo. Máy chủ từ chối mã. Sau khi thêm sản phẩm thứ hai, phép tính thử trả về mức giảm dương. Ca thử gửi hai lần cùng yêu cầu đặt hàng với một khóa lũy đẳng. Bảng tổng quan ghi nhận một phiên giỏ và một lượt chuyển đổi.

Kiểm tra xếp hạng. Hai sản phẩm lần lượt có tổng lượt xem là 3 và 2. Worker nhận tiếp giá trị cũ là 1 cho sản phẩm đầu và nhận lại giá trị 2 cho sản phẩm sau. Kết quả vẫn có hai sản phẩm, sản phẩm đầu giữ vị trí cao nhất. Ca thử kiểm tra thứ tự khi bản tin cũ hoặc trùng lặp đến sau.

Các phép thử dùng giá và tồn kho mô phỏng. Kết quả xác nhận hành vi của phần mềm trong các tình huống đã chạy. Hiệu quả kinh doanh của mã giảm giá và chất lượng gợi ý cần được đánh giá bằng dữ liệu hành vi thực tế.

---

### 3.12.2. Đối chiếu kết quả từ giỏ hàng đến sau giao hàng

Để kiểm tra các màn hình có phản ánh cùng một giao dịch hay không, nhóm theo dõi một đơn mua đèn bàn Halo. Khách chọn thanh toán khi nhận hàng và áp dụng mã DAISY10. Quản trị viên tiếp nhận đơn rồi chuyển lần lượt qua các bước xác nhận, xử lý, giao hàng và đã giao. Các ảnh tại mục 3.8 được chụp ở những thời điểm khác nhau của lượt thử [27].

@table Bảng 3.6. Đối chiếu đơn mua đèn bàn Halo giữa các màn hình

| Thời điểm | Điều người mua nhìn thấy | Cách đối chiếu |
| --- | --- | --- |
| Trước khi áp mã | Giá đèn 890.000 đồng. Phí giao hàng 30.000 đồng. | Giỏ phải trả 920.000 đồng khi chưa có ưu đãi. |
| Sau khi áp mã | Tiền giảm 89.000 đồng, tổng mới 831.000 đồng. | So sánh với giỏ ban đầu. Phí vận chuyển được giữ nguyên. |
| Khi nhận hàng | Đơn được chuyển sang trạng thái đã giao. | Tổng quan của cửa hàng ghi nhận một đơn đã giao và đã thanh toán với giá trị 831.000 đồng. |
| Sau khi nhận | Người mua đăng nhận xét cho đúng sản phẩm đã nhận. | Quản trị viên tìm thấy bài trong danh sách kiểm duyệt. Sau khi ẩn, bài không còn hiển thị công khai. |

Ý nghĩa đối với người sử dụng

Nếu người mua thắc mắc vì sao số tiền thu hộ là 831.000 đồng, nhân viên có thể giải thích dựa trên giá lúc đặt, tiền giảm và phí giao hàng. Giá hiện tại của đèn có thể đã thay đổi nên không phù hợp để tính lại số tiền của đơn cũ.

Về phía quản trị, một đơn được tạo đã đủ để ghi nhận giỏ chuyển đổi. Để tính vào giá trị đơn đã giao và đã thanh toán, đơn còn phải hoàn tất giao hàng và thanh toán. Phân biệt hai thời điểm này giúp cửa hàng tránh coi mọi đơn vừa đặt là doanh thu đã thu được.

---

## 3.13. Hạn chế và hướng phát triển

@table Bảng 3.7. Rủi ro đối với người mua và hướng khắc phục

| Tình huống | Ảnh hưởng | Hướng xử lý đề xuất |
| --- | --- | --- |
| Đóng thẻ hoặc đổi thiết bị khi chưa thấy mã đơn. | Khóa trong sessionStorage có thể bị mất. Nếu đặt lại bằng khóa mới, khách có nguy cơ tạo thêm đơn. | Lưu phiên xác nhận trên máy chủ và tra cứu đơn theo tài khoản, giỏ và báo giá trước khi cho đặt lại. |
| Sự kiện xem hàng dồn lại. | Thứ tự gợi ý có thể cập nhật muộn. Khách có thể chưa nhận được thông báo dù đơn đã tạo. | Theo dõi riêng thông báo đơn, ưu tiên xử lý giao dịch và hiển thị trạng thái đơn từ dữ liệu gốc. |
| Cổng thanh toán phản hồi muộn hoặc gửi kết quả lặp. | Khách có thể đã bị trừ tiền nhưng đơn vẫn báo chờ. Phương thức Mock chưa kiểm chứng đối soát thật. | Xác thực kết quả từ nhà cung cấp, kiểm tra mã giao dịch và số tiền. Bổ sung trạng thái chờ đối soát và quy trình hoàn tiền. |
| Thiếu kích thước hoặc chất liệu chuẩn hóa. | Khách phải tự so sánh mô tả và khó chọn đồ vừa không gian. | Bổ sung trường kích thước theo đơn vị thống nhất, bộ lọc theo phòng và ảnh có tỷ lệ tham chiếu. |

Thứ tự ưu tiên

Trước khi tiếp nhận giao dịch thật, cửa hàng cần có cách tra cứu đơn sau khi mất kết nối và quy trình giải quyết chênh lệch thanh toán. Có thể kiểm tra bằng tình huống khách đặt trên điện thoại, đóng trình duyệt rồi đăng nhập lại trên máy tính. Kết quả cần đạt là tìm được đúng đơn đã tạo và không phát sinh thêm lần trừ kho.

Với phần khám phá sản phẩm, nên thử nghiệm bộ lọc kích thước trên một nhóm hàng như bàn làm việc. Quan sát khách tìm được sản phẩm vừa không gian hay phải mở nhiều trang để tự so sánh. Đây là căn cứ để quyết định mở rộng sang nhóm hàng khác.
