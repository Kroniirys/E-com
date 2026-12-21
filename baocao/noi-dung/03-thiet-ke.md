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

Lược đồ phiên bản 6 có 29 bảng ứng dụng. So với phiên bản 5, bảng product_views tổng hợp lượt xem theo sản phẩm và ngày UTC, còn cart_sessions ghi thời điểm mở, đóng giỏ và mã đơn nếu có. Cột campaign trong bảng coupons phân biệt mã riêng, Flash Sale và combo. Hình 3.3 tập trung vào các quan hệ quyết định việc tạo đơn và trừ kho [28].

@figure erd.png Hình 3.3. Quan hệ rút gọn của giỏ hàng, đơn và kho

@table Bảng 3.2. Dữ liệu cốt lõi
| Nhóm thực thể | Quy tắc cần giữ |
| Tài khoản, địa chỉ, phiên | Địa chỉ và phiên gắn với người dùng. Các yêu cầu riêng tư được kiểm tra chủ sở hữu. |
| Sản phẩm, kho, biến động | Sản phẩm nhận diện bằng SKU. Tồn kho hiện hành được đối chiếu với các biến động. |
| Đơn, chi tiết, thanh toán | Đơn lưu thông tin giá tại lúc mua. Một đơn có một thanh toán và có thể có nhiều lượt thử mô phỏng. |
| Coupon, đánh giá, thông báo | Lượt dùng coupon gắn với đơn. Review gắn khách và sản phẩm. Thông báo được đọc theo chủ sở hữu. |
---
## 3.4. Checkout và chuyển trạng thái đơn

Khi khách xác nhận, WAS kiểm tra phiên bản giỏ và mã băm của báo giá. Nếu giá hoặc ưu đãi thay đổi, khách phải xem lại tổng tiền. Khi hợp lệ, một giao dịch ghi đơn, chi tiết, thanh toán, lượt dùng mã và sự kiện, đồng thời trừ kho và đóng giỏ. Nếu khách gửi lại cùng khóa lũy đẳng và nội dung, WAS trả đơn đã tạo [2], [28].

@figure checkout-replay.png Hình 3.4. Cách Daisy xử lý yêu cầu checkout được gửi lại

@figure trang-thai.png Hình 3.5. Các trạng thái chính của đơn hàng

Đơn COD chờ quản trị xác nhận. Sau khi đã xác nhận, đơn được xử lý, giao vận và hoàn thành. Thanh toán COD chuyển sang đã trả khi giao thành công. Đơn chờ hoặc đã xác nhận có thể hủy nếu đủ điều kiện và chưa trả tiền. Hủy hợp lệ hoàn kho đúng một lần.

Với thanh toán mô phỏng, một lần thử thất bại để đơn và thanh toán ở trạng thái chờ, cho phép tạo lần thử mới. Lần thử thành công đánh dấu đã trả tiền và xác nhận đơn. Nhánh kết thúc thất bại của đơn được quản trị xử lý theo quy tắc, tách riêng với thất bại của một lần thử [2].
---
## 3.5. Thiết kế giao diện API

Hợp đồng OpenAPI mô tả 70 thao tác HTTP. Ngoài các nhóm trong Bảng 3.3, GET /api/v1/offers trả các mã công khai còn hiệu lực và còn lượt dùng. GET /api/v1/popular gợi ý tối đa bốn sản phẩm còn hàng dựa trên lượt xem bảy ngày gần nhất [28].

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
---

## 3.7. Cấu trúc triển khai và thứ tự khởi động

**Phạm vi.** Hình 3.2 mô tả các thành phần khi hệ thống đang chạy. Hình 3.7 trình bày điều kiện để từng thành phần được khởi động theo tệp docker-compose.yml. Hai nhánh dùng chung dữ liệu đã khởi tạo. Redis và RabbitMQ có thể khởi động song song với PostgreSQL.

@figure khoi-dong.png Hình 3.7. Điều kiện khởi động các dịch vụ Daisy

**Khởi tạo dữ liệu.** Sau khi PostgreSQL vượt qua kiểm tra kết nối, tiến trình migrate áp dụng lần lượt các thay đổi lược đồ còn thiếu. Tiến trình seed chỉ nạp dữ liệu ban đầu khi migrate hoàn tất thành công. Nếu một bước thất bại, API và worker phải chờ để tránh đọc dữ liệu chưa sẵn sàng.

**Nhánh phục vụ khách hàng.** Sau bước seed, dịch vụ app chờ Redis sẵn sàng. Khi API vượt qua kiểm tra sức khỏe, Docker Compose khởi động frontend và Prometheus. Nginx phục vụ giao diện và chuyển tiếp yêu cầu API tới WAS. Các mô-đun nghiệp vụ cùng chạy trong WAS và dùng chung PostgreSQL.

**Nhánh xử lý nền.** Worker chờ thêm RabbitMQ. Khi khách đặt hàng, WAS ghi đơn và sự kiện vào PostgreSQL trong cùng giao dịch. Worker chuyển sự kiện qua RabbitMQ để xử lý thông báo. Nếu broker chưa sẵn sàng, nhánh API vẫn có thể khởi động khi thỏa các điều kiện riêng.

**Cách xác định lỗi.** Nếu giao diện chưa mở được, lần lượt kiểm tra kết quả migrate, seed và tình trạng API. Nếu đã có đơn nhưng chưa có thông báo, đối chiếu bản ghi outbox_events với trạng thái worker và RabbitMQ trước khi thử lại.

---

## 3.8. Cấu trúc cơ sở dữ liệu và ràng buộc toàn vẹn

**Tổ chức lược đồ.** Daisy xây dựng 29 bảng qua sáu phiên bản trong thư mục was/migrations. Phiên bản 1 tạo cấu hình cửa hàng. Phiên bản 2 thêm tài khoản, phân quyền, danh mục và kho. Phiên bản 3 bổ sung giỏ, đơn hàng, thanh toán và sự kiện chờ gửi.

@figure luoc-do.png Hình 3.8. Quan hệ từ giỏ hàng và đơn hàng đến các bảng chi tiết

**Mở rộng dữ liệu.** Phiên bản 4 bổ sung mã ưu đãi, lịch sử sử dụng và đánh giá. Phiên bản 5 quản lý phiên bản bộ nhớ đệm, sự kiện đã xử lý và thông báo. Phiên bản 6 thêm lượt xem theo ngày, phiên giỏ hàng và loại chiến dịch ưu đãi [28].

**Khóa và quan hệ.** Trong cart_items, hai khóa ngoại cart_id và product_id tham chiếu tới carts và products. Cặp này phải duy nhất nên khi khách mua thêm cùng một sản phẩm, hệ thống tăng số lượng trên dòng hiện có. Trong order_items, thành tiền phải bằng đơn giá tại lúc đặt nhân với số lượng từ 1 đến 1.000.

**Kiểm soát thanh toán.** Khóa ngoại order_id trong payments có ràng buộc duy nhất, do đó một đơn có tối đa một bản ghi thanh toán. Mỗi lần thử gắn với payment_id. Hai chỉ mục duy nhất có điều kiện giới hạn mỗi thanh toán ở tối đa một lần đang chờ và một lần thành công.

**Đo chuyển đổi.** Chỉ mục cart_sessions_open giới hạn mỗi giỏ ở một phiên chưa có thời điểm kết thúc. Cột order_id cho phép để trống nhưng phải duy nhất khi có giá trị. Nhờ vậy, một đơn không thể được tính cho hai phiên giỏ khác nhau.

---

## 3.9. Tìm kiếm và xếp hạng sản phẩm

**Mục tiêu.** Khách muốn tìm sản phẩm đang thu hút sự chú ý hoặc được mua nhiều. Daisy cho phép kết hợp cách xếp hạng với các bộ lọc để so sánh sản phẩm trong cùng một nhóm.

@figure xep-hang.png Hình 3.9. Hai cách xếp hạng sản phẩm trên Daisy

**Đầu vào.** Khách chọn danh mục, khoảng giá và các điều kiện như còn hàng, đang giảm giá hoặc mức đánh giá tối thiểu. Một sản phẩm được coi là đang giảm giá khi giá gốc cao hơn giá bán hiện tại. Điều kiện còn hàng yêu cầu số lượng tồn lớn hơn 0.

**Quy tắc tính điểm.** Mục Xu hướng cộng lượt xem từ đầu ngày cách đây sáu ngày theo giờ UTC đến hiện tại. Mục Bán chạy xét các đơn được tạo trong 30 ngày gần nhất, đã giao và đã thanh toán. Mỗi dòng hàng đóng góp số lượng sản phẩm đã mua vào tổng điểm.

**Đầu ra.** Daisy chỉ đưa vào bảng xếp hạng những sản phẩm có dữ liệu tương ứng trong kỳ và thỏa bộ lọc. Điểm cao đứng trước. Khi bằng điểm, hệ thống sắp theo mã định danh để giữ thứ tự ổn định khi phân trang. Nếu không có kết quả, khách có thể bỏ bớt điều kiện lọc.

**Ví dụ minh họa.** Áo A có 120 lượt xem và bán được 3 chiếc. Áo B có 80 lượt xem và bán được 9 chiếc. A đứng trước B ở mục Xu hướng, còn B đứng trước A ở mục Bán chạy. Nếu B hết hàng và khách bật bộ lọc còn hàng, B bị loại khỏi cả hai danh sách.

---

## 3.10. Áp dụng mã combo khi đặt hàng

**Tác nhân và mục tiêu.** Khách đã đăng nhập muốn biết số tiền thực trả trước khi đặt hàng. Quản trị viên cấu hình mã, thời hạn, số lượt sử dụng và mức chi tối thiểu. Daisy kiểm tra điều kiện combo ở cả bước xem trước và bước tạo đơn.

@figure ma-combo.png Hình 3.10. Kiểm tra mã combo lúc xem trước và đặt hàng

**Điều kiện đầu vào.** Giỏ phải có sản phẩm hợp lệ và phiên bản gửi lên phải khớp với dữ liệu hiện tại. Mã combo yêu cầu ít nhất hai sản phẩm khác nhau. Ví dụ, hai chiếc áo cùng mã sản phẩm vẫn chỉ tạo một dòng giỏ. Thêm một chiếc túi sẽ tạo dòng thứ hai.

**Luồng chính.** Máy chủ kiểm tra mã đang bật, chưa hết hạn, còn lượt sử dụng và đạt giá trị tối thiểu. Nếu hợp lệ, hệ thống trả về mức giảm, tổng cần trả và mã băm của báo giá. Việc xem trước chưa tiêu hao lượt sử dụng.

**Khi xác nhận.** Máy chủ khóa bản ghi mã ưu đãi, đọc lại giỏ và tính lại báo giá. Nếu dữ liệu khớp và các điều kiện đặt hàng đều đạt, giao dịch lưu đơn, thông tin ưu đãi và lượt sử dụng mã.

**Trường hợp ngoại lệ.** Nếu khách sửa giỏ ở cửa sổ khác, phiên bản cũ gây lỗi CART_CHANGED. Nếu giá thay đổi khiến mã băm khác với báo giá đã xác nhận, máy chủ trả về QUOTE_CHANGED. Khách cần xem lại số tiền trước khi gửi yêu cầu mới.

---

## 3.11. Đánh giá sản phẩm và kiểm duyệt

**Mục tiêu.** Khách chia sẻ trải nghiệm với sản phẩm đã nhận. Quản trị viên có thể ẩn hoặc khôi phục nội dung và ghi lại lý do. Khách xem trang sản phẩm chỉ thấy các đánh giá đang công khai và chưa bị xóa.

@figure kiem-duyet.png Hình 3.11. Phạm vi hiển thị của đánh giá sau kiểm duyệt

**Xác minh quyền.** Daisy đối chiếu mã người dùng với chủ đơn và tìm sản phẩm trong chi tiết đơn đã giao (Delivered). Đơn đang vận chuyển chưa đủ điều kiện. Nếu khách đã đánh giá sản phẩm, hệ thống trả về ALREADY_REVIEWED. Sản phẩm ngừng hoạt động cũng không nhận đánh giá mới.

**Ghi nhận.** Khách gửi điểm nguyên từ 1 đến 5 sao và nội dung dài từ 1 đến 2.000 ký tự sau khi bỏ khoảng trắng hai đầu. Máy chủ kiểm tra lại quyền, gắn đánh giá với khách, sản phẩm và đơn phù hợp, sau đó đặt trạng thái ban đầu là công khai.

**Kiểm duyệt.** Khi đổi trạng thái hiển thị, quản trị viên nhập lý do dài từ 1 đến 500 ký tự. Hệ thống lưu người thực hiện và thời điểm thao tác. Danh sách công khai và phép tính điểm trung bình cùng sử dụng điều kiện hiển thị.

**Ví dụ kiểm chứng.** Một sản phẩm có hai đánh giá công khai, lần lượt 5 sao và 3 sao. Điểm trung bình là 4. Khi quản trị viên ẩn bài 3 sao, trang sản phẩm còn một bài với điểm trung bình 5. Khi khôi phục bài đó, điểm trung bình trở lại 4.

---

## 3.12. Biểu đồ tuần tự các nghiệp vụ chính

### 3.12.1. Tra cứu danh mục và nạp bộ nhớ đệm

Các biểu đồ sau đọc từ trên xuống. Mũi tên liền biểu diễn yêu cầu, mũi tên đứt biểu diễn phản hồi. Hình 3.12 mô tả lần đầu khách mở danh sách khi khóa tương ứng chưa có trong Redis.

@figure tuan-tu-12.png Hình 3.12. Truy vấn danh mục khi chưa có dữ liệu trong Redis

**Điểm cần phân biệt**

Nếu bước 5 đã trả về dữ liệu hợp lệ, WAS bỏ qua bước 6 và 7. Nếu lỗi xảy ra lúc lưu bộ đệm, WAS vẫn có thể trả kết quả đã lấy từ PostgreSQL. Vì vậy chỉ nhìn thời gian mở trang chưa đủ để xác định Redis có phục vụ yêu cầu hay không.

> Cách kiểm chứng • Lặp lại cùng bộ lọc khi phiên bản chưa đổi, so sánh số lần tìm thấy và số lần thiếu dữ liệu trong bộ đệm. Truy vấn quản trị nằm ngoài luồng này.

---

### 3.12.2. Đặt hàng và khôi phục khi mất phản hồi

Tình huống minh họa giả định máy chủ đã hoàn tất giao dịch nhưng phản hồi đầu tiên bị mất. Bước 7 lặp lại yêu cầu ban đầu. Bước 8 gộp thao tác tra cứu kết quả đã lưu trong idempotency_records.

@figure tuan-tu-13.png Hình 3.13. Ghi đơn và trả lại kết quả cho cùng khóa yêu cầu

**Điểm cần phân biệt**

Khi cùng người dùng và nghiệp vụ sử dụng lại khóa K, máy chủ còn so sánh dấu vết nội dung. Nội dung khác dẫn đến xung đột. Nếu người dùng đổi địa chỉ sau khi mất phản hồi, cần xác định đơn cũ đã tồn tại chưa trước khi tạo yêu cầu khác.

> Đối chiếu • Kiểm tra mã đơn, số dòng biến động kho và số lần sử dụng ưu đãi. Hai phản hồi cùng mã đơn chỉ là một phần bằng chứng. Nhật ký kho mới cho biết hàng có bị trừ hai lần hay không.

---

### 3.12.3. Xác nhận thanh toán mô phỏng

Khách chọn phương thức Mock. Lần thử chỉ được tạo khi thanh toán đang chờ và chưa có lần thử đang chờ hoặc đã thành công. Bước 7 và 8 nằm trong cùng giao dịch do dịch vụ đơn hàng điều phối.

@figure tuan-tu-14.png Hình 3.14. Lần thử thanh toán mô phỏng thành công

**Điểm cần phân biệt**

Mã đơn, mã thanh toán và mã lần thử nhận diện ba đối tượng khác nhau. Một lần thử thất bại không đồng nghĩa đơn đã bị hủy. Khi thử lại, cần kiểm tra điều kiện trên thanh toán hiện tại. Mô hình này chưa chứng minh khả năng đối soát với cổng thanh toán bên ngoài.

> Đối chiếu • Sau khi thành công, kiểm tra trạng thái Paid của thanh toán, Confirmed của đơn và thời điểm đổi trạng thái trong order_status_history. Xem thêm Hình 4.2.

---

### 3.12.4. Phát hành sự kiện và xử lý bản tin trùng

Bộ phát và bộ nhận là hai vai trò của worker. Biểu đồ minh họa một thứ tự thực thi hợp lệ. RabbitMQ có thể chuyển bản tin cho bộ nhận trước khi bộ phát hoàn tất cập nhật ở bước 4.

@figure tuan-tu-15.png Hình 3.15. Từ hàng chờ sự kiện đến thông báo cá nhân

**Điểm cần phân biệt**

Nếu bộ nhận dừng sau khi đã ghi dữ liệu nhưng trước bước 8, broker có thể giao lại cùng bản tin. Khóa ghép trong processed_events phân biệt lần xử lý theo từng bộ nhận. Một bộ nhận khác vẫn có thể thực hiện phần việc riêng cho cùng sự kiện.

> Ca thử liên quan • TestPhase05CommitBeforeAckRedelivery kiểm tra cửa sổ lỗi giữa lúc lưu kết quả và lúc xác nhận. Đối chiếu event_id trong notifications thay vì chỉ đếm tổng số thông báo của cả đơn.
