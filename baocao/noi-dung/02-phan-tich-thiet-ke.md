# CHƯƠNG 2. PHÂN TÍCH VÀ THIẾT KẾ HỆ THỐNG

## 2.1. Yêu cầu chức năng và phi chức năng

@table Bảng 2.1. Yêu cầu và tiêu chí kiểm chứng

| Nhóm | Tiêu chí |
| Danh mục và kho | Khách lọc được sản phẩm, quản trị điều chỉnh kho có lịch sử, giao dịch thiếu hàng không làm kho âm. |
| Giỏ và đơn | Tổng tiền được xác nhận khi checkout, gửi lại cùng yêu cầu chỉ tạo một đơn, hủy hợp lệ hoàn kho một lần. |
| Thanh toán, coupon và đánh giá | COD và mô phỏng có trạng thái riêng, coupon được kiểm điều kiện, review cần đơn đã giao. |
| Quyền và phiên | Chức năng quản trị yêu cầu quyền Admin. Khách chỉ đọc và sửa tài nguyên của mình. |
| Thông báo và quan sát | Thay đổi đơn sinh thông báo, giao lại sự kiện không nhân bản thông báo, monitor phân biệt mất dữ liệu với số 0. |

Khách bắt đầu hành trình từ danh mục rồi đăng nhập để tạo đơn. Khi tổng tiền thay đổi hoặc số lượng không còn đủ, Viewer hiển thị trạng thái để khách kiểm lại trước khi tiếp tục. Admin có thể xác nhận và chuyển đơn theo quy tắc. Trạng thái sau cùng hiển thị qua lịch sử và thông báo [2], [4].

---

### 2.1.1. Biểu đồ ca sử dụng

@figure use-case-v6.png Hình 2.1. Tác nhân và ca sử dụng trong phạm vi Daisy

Khách chưa đăng nhập có thể tra cứu sản phẩm. Người mua là khách đã xác thực và chỉ được thao tác trên giỏ, đơn, đánh giá của mình. Quản trị viên có quyền vận hành cửa hàng. Các đường nối biểu diễn quyền tham gia từng ca sử dụng. Worker và cơ sở dữ liệu thuộc bên trong hệ thống.

UC01–UC05 mô tả hành trình mua hàng. UC06–UC09 mô tả hoạt động quản trị. Khi đơn chưa đủ điều kiện chuyển trạng thái, cả hai phía phải tiếp tục nhìn thấy trạng thái đã được ghi nhận gần nhất.

---

### 2.1.2. Đặc tả ca sử dụng của khách hàng

UC01 · Tra cứu sản phẩm

Khách xem hoặc người mua mở cửa hàng. Chọn nhóm, khoảng giá và thứ tự. Mở chi tiết một sản phẩm đang bán. Không có kết quả thì điều chỉnh bộ lọc. Khi hợp lệ, hiển thị giá và ảnh.

UC02 · Quản lý giỏ hàng

Người mua đăng nhập, sản phẩm đang bán. Chọn số lượng, thêm vào giỏ, điều chỉnh hoặc xóa dòng hàng. Nếu số lượng vượt tồn, báo lỗi. Thay đổi hợp lệ cập nhật tổng và phiên bản giỏ.

UC03 · Đặt hàng

Giỏ có hàng và địa chỉ hợp lệ. Người mua chọn cách trả tiền, xem ưu đãi rồi xác nhận. Máy chủ kiểm lại giá và tồn. Giá đổi thì yêu cầu xem lại. Khi thành công, tạo một đơn và trừ kho đúng một lần.

UC04 · Theo dõi và thanh toán

Người mua sở hữu đơn. Xem lịch sử. Với đơn Mock đang chờ, mở lần thử và xác nhận kết quả mô phỏng. Lần thử thất bại được lưu riêng. Thành công chuyển đơn sang đã xác nhận.

UC05 · Đánh giá sản phẩm

Người mua đã nhận đúng sản phẩm. Chọn số sao và gửi nội dung. Dịch vụ kiểm tra đơn đã giao. Từ chối đánh giá lặp. Bài hợp lệ tham gia tính điểm khi công khai.

---

### 2.1.3. Đặc tả ca sử dụng của quản trị viên

UC06 · Quản lý hàng và kho

Quản trị viên đã xác thực. Chọn sản phẩm, kiểm tra số tồn và ghi điều chỉnh kèm lý do. Từ chối khi số tồn âm. Thay đổi hợp lệ có nhật ký trước và sau.

UC07 · Xử lý đơn hàng

Quản trị viên mở đơn đang xử lý. Kiểm tra phương thức thanh toán, xác nhận rồi cập nhật các bước giao hàng. Từ chối bước sai thứ tự. Bước hợp lệ tạo lịch sử và sự kiện.

UC08 · Kiểm duyệt đánh giá

Quản trị viên chọn một bài đánh giá. Đọc nội dung, ghi lý do và chọn ẩn hoặc khôi phục. Thiếu lý do thì từ chối. Danh sách và điểm trung bình chỉ tính bài công khai.

UC09 · Theo dõi hệ thống

Quản trị viên mở trang giám sát. Đọc trạng thái dịch vụ và so sánh độ trễ với lượng sự kiện chờ. Nếu thiếu mẫu, kiểm tra thời điểm cập nhật và nguồn đo trước khi kết luận.

Kiểm thử quyền cần bao gồm cả yêu cầu từ tài khoản khách gửi trực tiếp tới API quản trị. Việc ẩn nút trên giao diện chỉ giúp người dùng nhận biết chức năng được phép. Máy chủ phải kiểm tra lại quyền trước mọi thay đổi.

---

### 2.1.4. Đặc tả chi tiết UC03 – Đặt hàng

Mục tiêu và điều kiện khởi tạo

Người mua muốn xác nhận tổng tiền và nhận được một mã đơn duy nhất. Khách đã đăng nhập, có giỏ không rỗng và chọn địa chỉ thuộc tài khoản. Sự kiện bắt đầu là thao tác xác nhận đặt hàng tại Hình 3.2.

Luồng thành công

1. Viewer hiển thị số lượng, giá từng dòng, phí vận chuyển và mức giảm. Khách chọn phương thức thanh toán, kiểm tra tổng tiền và xác nhận.

2. Viewer lưu khóa yêu cầu và gửi mã địa chỉ, phiên bản giỏ, mã băm báo giá, phương thức thanh toán và mã ưu đãi nếu có.

3. Máy chủ kiểm tra người mua và khóa yêu cầu. Với yêu cầu mới, dịch vụ khóa giỏ và sản phẩm liên quan, đọc lại giá, kiểm tra số lượng và tính lại ưu đãi.

4. Khi báo giá còn hiệu lực, dịch vụ ghi đơn và chi tiết, trừ kho, ghi nhận lượt dùng mã nếu có, tạo thanh toán và lưu sự kiện trong cùng giao dịch.

5. Máy chủ trả mã đơn. Khách có thể mở lịch sử đơn ngay cả khi thông báo chưa được chuyển đến hộp thư.

Luồng thay thế và hậu điều kiện

Nếu đã có kết quả cho cùng khóa và nội dung, bước 3 trả lại kết quả trước. Nếu cùng khóa nhưng nội dung khác, dịch vụ báo xung đột. Khi giá thay đổi hoặc hàng không đủ, khách cần tải lại giỏ và xác nhận lại các lựa chọn.

Nếu bước 4 thất bại, giao dịch hoàn tác. Sau một lần thành công, mỗi dòng hàng có đúng lượng xuất kho tương ứng. Có thể kiểm chứng bằng cách đối chiếu order_items, inventory_transactions và mã đơn gắn với cart_sessions. Biểu đồ tuần tự ở mục 2.12.2 minh họa trường hợp mất phản hồi.

---

## 2.2. Kiến trúc logic và triển khai cục bộ

Viewer và WAS giao tiếp qua HTTP. WAS tách các mô-đun theo nghiệp vụ như tài khoản, catalog, giỏ và đơn, cùng dùng một cơ sở dữ liệu. Worker chạy tiến trình riêng cho chuyển sự kiện và thông báo. Nginx làm điểm vào trên Docker. Prometheus thu thập chỉ số của API và worker. Khi người quản trị mở monitor, Viewer gọi WAS để nhận ảnh chụp trạng thái và lịch sử đo [1], [2], [5].

@figure kien-truc.png Hình 2.2. Luồng nghiệp vụ và luồng quan sát trong môi trường local

Giải pháp giữ một mô hình dữ liệu giao dịch chung để checkout có thể ghi đồng thời thay đổi đơn, kho và thanh toán. Việc chuyển thông báo ra worker giảm phụ thuộc vào độ sẵn sàng của broker trong giao dịch đặt hàng. Khi RabbitMQ gián đoạn, sự kiện đã lưu có thể được chuyển tiếp sau khi broker phục hồi.

---

## 2.3. Thiết kế dữ liệu

Lược đồ phiên bản 6 có 29 bảng. Hình 2.3 tập trung vào các quan hệ mua hàng. PK là khóa chính, FK là khóa ngoại. Ký hiệu 0..* cho phép nhiều bản ghi, 0..1 cho phép tối đa một. Phụ lục D liệt kê đầy đủ các trường và các khóa ngoại, kể cả các liên kết lược bỏ trên hình [28].

@figure erd-v6.png Hình 2.3. Sơ đồ thực thể và bội số quan hệ mua hàng

Cách đọc quan hệ

Một khách hàng có thể chưa có giỏ hoặc có một giỏ, nhưng có thể tạo nhiều đơn theo thời gian. Một đơn có thể có nhiều dòng chi tiết. Mỗi dòng thuộc đúng một đơn và tham chiếu đúng một sản phẩm. Bảng thanh toán chỉ cho phép tối đa một bản ghi cho mỗi đơn, trong khi các lần thử có thể phát sinh nhiều lần.

Đường nối giữa sản phẩm và nhật ký kho thể hiện quan hệ một với nhiều. Bảng inventory giữ số tồn hiện hành. Khi đối chiếu, cần so sánh giá trị này với lịch sử tăng giảm thay vì đếm số dòng giao dịch.

---

@table Bảng 2.2. Dữ liệu cốt lõi

| Nhóm thực thể | Quy tắc cần giữ |
| Tài khoản, địa chỉ, phiên | Địa chỉ và phiên gắn với người dùng. Các yêu cầu riêng tư được kiểm tra chủ sở hữu. |
| Sản phẩm, kho, biến động | Sản phẩm nhận diện bằng SKU. Tồn kho hiện hành được đối chiếu với các biến động. |
| Đơn, chi tiết, thanh toán | Đơn lưu thông tin giá tại lúc mua. Một đơn có một thanh toán và có thể có nhiều lượt thử mô phỏng. |
| Coupon, đánh giá, thông báo | Lượt dùng coupon gắn với đơn. Review gắn khách và sản phẩm. Thông báo được đọc theo chủ sở hữu. |

Hai bảng cart_items và order_items cùng tham chiếu sản phẩm nhưng có vòng đời khác nhau. Cart_items phản ánh lựa chọn có thể sửa. Order_items giữ đơn giá tại thời điểm mua, vì vậy cập nhật giá danh mục không được làm đổi lịch sử đơn.

Dữ liệu bổ sung ở phiên bản 6

Mỗi sản phẩm có thể có nhiều dòng product_views, mỗi ngày UTC tối đa một dòng. Khóa ghép (day, product_id) làm cho các lượt xem cùng sản phẩm trong ngày cập nhật chung một bản ghi. Khi nhiều người đồng thời mở một mặt hàng phổ biến, các giao dịch có thể phải chờ nhau tại đây.

Một giỏ có thể trải qua nhiều phiên cart_sessions. Chỉ mục duy nhất có điều kiện bảo đảm tối đa một phiên đang mở cho mỗi giỏ. Nếu khách bỏ giỏ, order_id có thể trống. Khi mua thành công, mã đơn chỉ được liên kết với một phiên.

Dữ liệu sự kiện và dữ liệu nghiệp vụ

Trường aggregate_id của outbox_events được diễn giải theo loại đối tượng. Với product.viewed, mã này đối chiếu với sản phẩm và aggregate_version là tổng lượt trong ngày. Đây là liên hệ do ứng dụng quản lý, khác với khóa ngoại product_id trong product_views.

---

## 2.4. Checkout và chuyển trạng thái đơn

Khi khách xác nhận, WAS kiểm tra phiên bản giỏ và mã băm của báo giá. Nếu giá hoặc ưu đãi thay đổi, khách phải xem lại tổng tiền. Khi hợp lệ, một giao dịch ghi đơn, chi tiết, thanh toán, lượt dùng mã và sự kiện, đồng thời trừ kho và đóng giỏ. Nếu khách gửi lại cùng khóa lũy đẳng và nội dung, WAS trả đơn đã tạo [2], [28].

@figure checkout-replay.png Hình 2.4. Cách Daisy xử lý yêu cầu checkout được gửi lại

@figure trang-thai.png Hình 2.5. Các trạng thái chính của đơn hàng

Đơn COD chờ quản trị xác nhận. Sau khi đã xác nhận, đơn được xử lý, giao vận và hoàn thành. Thanh toán COD chuyển sang đã trả khi giao thành công. Đơn chờ hoặc đã xác nhận có thể hủy nếu đủ điều kiện và chưa trả tiền. Hủy hợp lệ hoàn kho đúng một lần.

Với thanh toán mô phỏng, một lần thử thất bại để đơn và thanh toán ở trạng thái chờ, cho phép tạo lần thử mới. Lần thử thành công đánh dấu đã trả tiền và xác nhận đơn. Nhánh kết thúc thất bại của đơn được quản trị xử lý theo quy tắc, tách riêng với thất bại của một lần thử [2].

---

## 2.5. Thiết kế giao diện API

Hợp đồng OpenAPI mô tả 70 thao tác HTTP. Ngoài các nhóm trong Bảng 2.3, GET /api/v1/offers trả các mã công khai còn hiệu lực và còn lượt dùng. GET /api/v1/popular gợi ý tối đa bốn sản phẩm còn hàng dựa trên lượt xem bảy ngày gần nhất [28].

@table Bảng 2.3. Nhóm API đại diện

| Phương thức và đường dẫn | Người dùng | Kết quả nghiệp vụ |
| GET /api/v1/products | Công khai | Danh sách sản phẩm theo truy vấn và danh mục. |
| POST /api/v1/auth/login | Công khai | Thiết lập phiên sau khi xác thực. |
| POST /api/v1/orders | Khách hàng | Tạo đơn từ giỏ và thông tin giao hàng, trả đơn hoặc lỗi điều kiện. |
| GET /api/v1/orders | Khách hàng | Danh sách đơn thuộc tài khoản. |
| GET /api/v1/admin/monitor | Admin | Trạng thái dịch vụ và lịch sử chỉ số. |

## 2.6. Luồng sự kiện và quan sát

@figure su-kien.png Hình 2.6. Từ thay đổi đơn hàng đến thông báo

Trạng thái monitor được lấy từ các kiểm tra kết nối và chỉ số đo. Khi nguồn đo gián đoạn, màn hình báo thiếu mẫu hoặc giữ dữ liệu cũ kèm thời điểm cập nhật. Luồng này hỗ trợ phân tích lỗi trong demo, kể cả khi API nghiệp vụ vẫn trả lời [5].

---

## 2.7. Cấu trúc triển khai và thứ tự khởi động

Phạm vi. Hình 2.2 mô tả các thành phần khi hệ thống đang chạy. Hình 2.7 trình bày điều kiện để từng thành phần được khởi động theo tệp docker-compose.yml. Hai nhánh dùng chung dữ liệu đã khởi tạo. Redis và RabbitMQ có thể khởi động song song với PostgreSQL.

@figure khoi-dong.png Hình 2.7. Điều kiện khởi động các dịch vụ Daisy

Khởi tạo dữ liệu. Sau khi PostgreSQL vượt qua kiểm tra kết nối, tiến trình migrate áp dụng lần lượt các thay đổi lược đồ còn thiếu. Tiến trình seed chỉ nạp dữ liệu ban đầu khi migrate hoàn tất thành công. Nếu một bước thất bại, API và worker phải chờ để tránh đọc dữ liệu chưa sẵn sàng.

Nhánh phục vụ khách hàng. Sau bước seed, dịch vụ app chờ Redis sẵn sàng. Khi API vượt qua kiểm tra sức khỏe, Docker Compose khởi động frontend và Prometheus. Nginx phục vụ giao diện và chuyển tiếp yêu cầu API tới WAS. Các mô-đun nghiệp vụ cùng chạy trong WAS và dùng chung PostgreSQL.

Nhánh xử lý nền. Worker chờ thêm RabbitMQ. Khi khách đặt hàng, WAS ghi đơn và sự kiện vào PostgreSQL trong cùng giao dịch. Worker chuyển sự kiện qua RabbitMQ để xử lý thông báo. Nếu broker chưa sẵn sàng, nhánh API vẫn có thể khởi động khi thỏa các điều kiện riêng.

Cách xác định lỗi. Nếu giao diện chưa mở được, lần lượt kiểm tra kết quả migrate, seed và tình trạng API. Nếu đã có đơn nhưng chưa có thông báo, đối chiếu bản ghi outbox_events với trạng thái worker và RabbitMQ trước khi thử lại.

---

## 2.8. Cấu trúc cơ sở dữ liệu và ràng buộc toàn vẹn

Tổ chức lược đồ. Daisy xây dựng 29 bảng qua sáu phiên bản trong thư mục was/migrations. Phiên bản 1 tạo cấu hình cửa hàng. Phiên bản 2 thêm tài khoản, phân quyền, danh mục và kho. Phiên bản 3 bổ sung giỏ, đơn hàng, thanh toán và sự kiện chờ gửi.

@figure luoc-do.png Hình 2.8. Quan hệ từ giỏ hàng và đơn hàng đến các bảng chi tiết

Mở rộng dữ liệu. Phiên bản 4 bổ sung mã ưu đãi, lịch sử sử dụng và đánh giá. Phiên bản 5 quản lý phiên bản bộ nhớ đệm, sự kiện đã xử lý và thông báo. Phiên bản 6 thêm lượt xem theo ngày, phiên giỏ hàng và loại chiến dịch ưu đãi [28].

Khóa và quan hệ. Trong cart_items, hai khóa ngoại cart_id và product_id tham chiếu tới carts và products. Cặp này phải duy nhất nên khi khách mua thêm cùng một sản phẩm, hệ thống tăng số lượng trên dòng hiện có. Trong order_items, thành tiền phải bằng đơn giá tại lúc đặt nhân với số lượng từ 1 đến 1.000.

Kiểm soát thanh toán. Khóa ngoại order_id trong payments có ràng buộc duy nhất, do đó một đơn có tối đa một bản ghi thanh toán. Mỗi lần thử gắn với payment_id. Hai chỉ mục duy nhất có điều kiện giới hạn mỗi thanh toán ở tối đa một lần đang chờ và một lần thành công.

Đo chuyển đổi. Chỉ mục cart_sessions_open giới hạn mỗi giỏ ở một phiên chưa có thời điểm kết thúc. Cột order_id cho phép để trống nhưng phải duy nhất khi có giá trị. Nhờ vậy, một đơn không thể được tính cho hai phiên giỏ khác nhau.

---

## 2.9. Tìm kiếm và xếp hạng sản phẩm

Mục tiêu. Khách muốn tìm sản phẩm đang thu hút sự chú ý hoặc được mua nhiều. Daisy cho phép kết hợp cách xếp hạng với các bộ lọc để so sánh sản phẩm trong cùng một nhóm.

@figure xep-hang.png Hình 2.9. Hai cách xếp hạng sản phẩm trên Daisy

Đầu vào. Khách chọn danh mục, khoảng giá và các điều kiện như còn hàng, đang giảm giá hoặc mức đánh giá tối thiểu. Một sản phẩm được coi là đang giảm giá khi giá gốc cao hơn giá bán hiện tại. Điều kiện còn hàng yêu cầu số lượng tồn lớn hơn 0.

Quy tắc tính điểm. Mục Xu hướng cộng lượt xem từ đầu ngày cách đây sáu ngày theo giờ UTC đến hiện tại. Mục Bán chạy xét các đơn được tạo trong 30 ngày gần nhất, đã giao và đã thanh toán. Mỗi dòng hàng đóng góp số lượng sản phẩm đã mua vào tổng điểm.

Đầu ra. Daisy chỉ đưa vào bảng xếp hạng những sản phẩm có dữ liệu tương ứng trong kỳ và thỏa bộ lọc. Điểm cao đứng trước. Khi bằng điểm, hệ thống sắp theo mã định danh để giữ thứ tự ổn định khi phân trang. Nếu không có kết quả, khách có thể bỏ bớt điều kiện lọc.

Ví dụ minh họa. Áo A có 120 lượt xem và bán được 3 chiếc. Áo B có 80 lượt xem và bán được 9 chiếc. A đứng trước B ở mục Xu hướng, còn B đứng trước A ở mục Bán chạy. Nếu B hết hàng và khách bật bộ lọc còn hàng, B bị loại khỏi cả hai danh sách.

---

## 2.10. Áp dụng mã combo khi đặt hàng

Tác nhân và mục tiêu. Khách đã đăng nhập muốn biết số tiền thực trả trước khi đặt hàng. Quản trị viên cấu hình mã, thời hạn, số lượt sử dụng và mức chi tối thiểu. Daisy kiểm tra điều kiện combo ở cả bước xem trước và bước tạo đơn.

@figure ma-combo.png Hình 2.10. Kiểm tra mã combo lúc xem trước và đặt hàng

Điều kiện đầu vào. Giỏ phải có sản phẩm hợp lệ và phiên bản gửi lên phải khớp với dữ liệu hiện tại. Mã combo yêu cầu ít nhất hai sản phẩm khác nhau. Ví dụ, hai chiếc áo cùng mã sản phẩm vẫn chỉ tạo một dòng giỏ. Thêm một chiếc túi sẽ tạo dòng thứ hai.

Luồng chính. Máy chủ kiểm tra mã đang bật, chưa hết hạn, còn lượt sử dụng và đạt giá trị tối thiểu. Nếu hợp lệ, hệ thống trả về mức giảm, tổng cần trả và mã băm của báo giá. Việc xem trước chưa tiêu hao lượt sử dụng.

Khi xác nhận. Máy chủ khóa bản ghi mã ưu đãi, đọc lại giỏ và tính lại báo giá. Nếu dữ liệu khớp và các điều kiện đặt hàng đều đạt, giao dịch lưu đơn, thông tin ưu đãi và lượt sử dụng mã.

Trường hợp ngoại lệ. Nếu khách sửa giỏ ở cửa sổ khác, phiên bản cũ gây lỗi CART_CHANGED. Nếu giá thay đổi khiến mã băm khác với báo giá đã xác nhận, máy chủ trả về QUOTE_CHANGED. Khách cần xem lại số tiền trước khi gửi yêu cầu mới.

---

## 2.11. Đánh giá sản phẩm và kiểm duyệt

Mục tiêu. Khách chia sẻ trải nghiệm với sản phẩm đã nhận. Quản trị viên có thể ẩn hoặc khôi phục nội dung và ghi lại lý do. Khách xem trang sản phẩm chỉ thấy các đánh giá đang công khai và chưa bị xóa.

@figure kiem-duyet.png Hình 2.11. Phạm vi hiển thị của đánh giá sau kiểm duyệt

Xác minh quyền. Daisy đối chiếu mã người dùng với chủ đơn và tìm sản phẩm trong chi tiết đơn đã giao (Delivered). Đơn đang vận chuyển chưa đủ điều kiện. Nếu khách đã đánh giá sản phẩm, hệ thống trả về ALREADY_REVIEWED. Sản phẩm ngừng hoạt động cũng không nhận đánh giá mới.

Ghi nhận. Khách gửi điểm nguyên từ 1 đến 5 sao và nội dung dài từ 1 đến 2.000 ký tự sau khi bỏ khoảng trắng hai đầu. Máy chủ kiểm tra lại quyền, gắn đánh giá với khách, sản phẩm và đơn phù hợp, sau đó đặt trạng thái ban đầu là công khai.

Kiểm duyệt. Khi đổi trạng thái hiển thị, quản trị viên nhập lý do dài từ 1 đến 500 ký tự. Hệ thống lưu người thực hiện và thời điểm thao tác. Danh sách công khai và phép tính điểm trung bình cùng sử dụng điều kiện hiển thị.

Ví dụ kiểm chứng. Một sản phẩm có hai đánh giá công khai, lần lượt 5 sao và 3 sao. Điểm trung bình là 4. Khi quản trị viên ẩn bài 3 sao, trang sản phẩm còn một bài với điểm trung bình 5. Khi khôi phục bài đó, điểm trung bình trở lại 4.

---

## 2.12. Biểu đồ tuần tự các nghiệp vụ chính

### 2.12.1. Tra cứu danh mục và nạp bộ nhớ đệm

Các biểu đồ sau đọc từ trên xuống. Mũi tên liền biểu diễn yêu cầu, mũi tên đứt biểu diễn phản hồi. Hình 2.12 mô tả lần đầu khách mở danh sách khi khóa tương ứng chưa có trong Redis.

@figure tuan-tu-12.png Hình 2.12. Truy vấn danh mục khi chưa có dữ liệu trong Redis

Điểm cần phân biệt

Nếu bước 5 đã trả về dữ liệu hợp lệ, WAS bỏ qua bước 6 và 7. Nếu lỗi xảy ra lúc lưu bộ đệm, WAS vẫn có thể trả kết quả đã lấy từ PostgreSQL. Vì vậy chỉ nhìn thời gian mở trang chưa đủ để xác định Redis có phục vụ yêu cầu hay không.

Cách kiểm chứng • Lặp lại cùng bộ lọc khi phiên bản chưa đổi, so sánh số lần tìm thấy và số lần thiếu dữ liệu trong bộ đệm. Truy vấn quản trị nằm ngoài luồng này.

---

### 2.12.2. Đặt hàng và khôi phục khi mất phản hồi

Tình huống minh họa giả định máy chủ đã hoàn tất giao dịch nhưng phản hồi đầu tiên bị mất. Bước 7 lặp lại yêu cầu ban đầu. Bước 8 gộp thao tác tra cứu kết quả đã lưu trong idempotency_records.

@figure tuan-tu-13.png Hình 2.13. Ghi đơn và trả lại kết quả cho cùng khóa yêu cầu

Điểm cần phân biệt

Khi cùng người dùng và nghiệp vụ sử dụng lại khóa K, máy chủ còn so sánh dấu vết nội dung. Nội dung khác dẫn đến xung đột. Nếu người dùng đổi địa chỉ sau khi mất phản hồi, cần xác định đơn cũ đã tồn tại chưa trước khi tạo yêu cầu khác.

Đối chiếu • Kiểm tra mã đơn, số dòng biến động kho và số lần sử dụng ưu đãi. Hai phản hồi cùng mã đơn chỉ là một phần bằng chứng. Nhật ký kho mới cho biết hàng có bị trừ hai lần hay không.

---

### 2.12.3. Xác nhận thanh toán mô phỏng

Khách chọn phương thức Mock. Lần thử chỉ được tạo khi thanh toán đang chờ và chưa có lần thử đang chờ hoặc đã thành công. Bước 7 và 8 nằm trong cùng giao dịch do dịch vụ đơn hàng điều phối.

@figure tuan-tu-14.png Hình 2.14. Lần thử thanh toán mô phỏng thành công

Điểm cần phân biệt

Mã đơn, mã thanh toán và mã lần thử nhận diện ba đối tượng khác nhau. Một lần thử thất bại không đồng nghĩa đơn đã bị hủy. Khi thử lại, cần kiểm tra điều kiện trên thanh toán hiện tại. Mô hình này chưa chứng minh khả năng đối soát với cổng thanh toán bên ngoài.

Đối chiếu • Sau khi thành công, kiểm tra trạng thái Paid của thanh toán, Confirmed của đơn và thời điểm đổi trạng thái trong order_status_history. Xem thêm Hình 3.3.

---

### 2.12.4. Phát hành sự kiện và xử lý bản tin trùng

Bộ phát và bộ nhận là hai vai trò của worker. Biểu đồ minh họa một thứ tự thực thi hợp lệ. RabbitMQ có thể chuyển bản tin cho bộ nhận trước khi bộ phát hoàn tất cập nhật ở bước 4.

@figure tuan-tu-15.png Hình 2.15. Từ hàng chờ sự kiện đến thông báo cá nhân

Điểm cần phân biệt

Nếu bộ nhận dừng sau khi đã ghi dữ liệu nhưng trước bước 8, broker có thể giao lại cùng bản tin. Khóa ghép trong processed_events phân biệt lần xử lý theo từng bộ nhận. Một bộ nhận khác vẫn có thể thực hiện phần việc riêng cho cùng sự kiện.

Ca thử liên quan • TestPhase05CommitBeforeAckRedelivery kiểm tra cửa sổ lỗi giữa lúc lưu kết quả và lúc xác nhận. Đối chiếu event_id trong notifications thay vì chỉ đếm tổng số thông báo của cả đơn.

---

### 2.12.5. Trình tự ghi nhận lượt xem sản phẩm

@figure view-v6.png Hình 2.16. Ghi lượt xem khi Redis đã có chi tiết sản phẩm

Khi mở trang chi tiết, Viewer thêm view=true vào yêu cầu GET. Sau khi đọc sản phẩm thành công, API dành tối đa 250 ms cho RecordView. Một giao dịch tăng bộ đếm trong product_views và ghi product.viewed vào outbox_events. API chờ lần ghi này kết thúc nhưng không chờ RabbitMQ.

Nếu giao dịch ghi lượt xem lỗi, dịch vụ ghi cảnh báo và vẫn có thể trả HTTP 200 cho sản phẩm. Vì vậy cần đối chiếu số phản hồi với mức tăng bộ đếm, số sự kiện và điểm cuối trong Redis. Bộ nhận chỉ cập nhật khi tổng mới lớn hơn tổng đang lưu để bản tin lặp không cộng thêm lượt.
