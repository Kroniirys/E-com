# CHƯƠNG 1. TỔNG QUAN ĐỀ TÀI VÀ CƠ SỞ LÝ THUYẾT

## 1.1. Lý do chọn đề tài

Khi mua nội thất và thiết bị gia dụng qua web, khách hàng cần xem được hình ảnh, biết sản phẩm còn hàng, hiểu tổng chi phí và theo dõi đơn sau khi đặt. Ở phía quản trị, các thao tác cập nhật kho, xác nhận đơn và theo dõi giao hàng cần dựa trên cùng một trạng thái. Chênh lệch giữa giỏ hàng, tồn kho và đơn hàng có thể tạo đặt hàng sai hoặc khiến khách gửi lại cùng yêu cầu khi phản hồi bị gián đoạn.

Đồ án xây dựng Daisy, một website thương mại điện tử cho cửa hàng nội thất và thiết bị gia dụng. Hệ thống ghép luồng mua hàng với công cụ quản trị cửa hàng, xử lý thông báo và theo dõi trạng thái dịch vụ. Phạm vi một cửa hàng giúp tập trung vào các vấn đề có thể kiểm chứng, như chống tạo đơn trùng, hoàn kho khi hủy và phân quyền trên tài nguyên.

## 1.2. Mục tiêu và phương pháp đánh giá

Đồ án đặt ra ba mục tiêu có thể kiểm chứng. Khách phải hoàn tất được một lượt mua từ tìm sản phẩm đến đánh giá sau giao hàng. Nếu khách gửi lại yêu cầu vì mất kết nối, hệ thống chỉ tạo một đơn và trừ kho một lần. Khi thông báo chậm, quản trị viên cần xác định được giao dịch đã ghi thành công hay sự kiện còn chờ chuyển.

Để kiểm tra các mục tiêu này, nhóm chức năng mua hàng được thử trên trình duyệt, dữ liệu đơn được đối chiếu với nhật ký kho, còn quá trình chuyển sự kiện được theo dõi qua số bản ghi chờ xử lý. Các phép đo tải và kiểm thử chức năng được ghi theo từng đợt để tránh gán kết quả của phiên bản cũ cho phiên bản mới [4], [6], [8], [28].

Giỏ là bản ghi ý định mua. Tại thời điểm đặt hàng, hệ thống kiểm lại sản phẩm, số lượng và tổng tiền. Đơn được tạo với thông tin chụp tại thời điểm giao dịch để khách vẫn đọc đúng giá và địa chỉ đã dùng khi danh mục thay đổi về sau. Việc gửi lại yêu cầu đặt hàng phải được nhận diện để tránh tạo đơn và trừ kho lần hai [2].

---

## 1.3. Tác nhân và phạm vi

Daisy phục vụ quy trình bán hàng cho một cửa hàng. Khách tìm sản phẩm theo tên hoặc SKU, lọc theo danh mục và xem thông tin giá, ảnh, tồn kho. Sau khi đăng nhập, khách có thể lưu địa chỉ, thêm sản phẩm vào giỏ và tạo đơn. Quản trị viên theo dõi đơn, cập nhật tình trạng xử lý và kiểm tra biến động tồn kho.

@table Bảng 1.1. Tác nhân và quyền chính

| Tác nhân | Chức năng |
| Khách vãng lai | Xem danh mục, chi tiết sản phẩm, đánh giá công khai và đăng ký tài khoản. |
| Khách hàng | Quản lý hồ sơ và địa chỉ của mình, thao tác giỏ, đặt và theo dõi đơn, hủy đơn khi đủ điều kiện, đọc thông báo và đánh giá sản phẩm đã nhận. |
| Quản trị viên | Quản lý người dùng, sản phẩm, danh mục, kho, đơn, coupon và đánh giá. Xem tổng quan và monitor. |

Worker xử lý tác vụ nền sau khi nghiệp vụ đã ghi nhận sự kiện. Quyền truy cập API thuộc về người dùng theo vai trò và quan hệ sở hữu tài nguyên.

## 1.4. Giới hạn của đồ án

Daisy phục vụ một cửa hàng với một nguồn tồn kho. Khách có thể thanh toán khi nhận hàng (COD) hoặc thử thanh toán qua cổng mô phỏng. Hệ thống lưu danh sách yêu thích và lịch sử xem trong trình duyệt theo tài khoản hoặc phiên khách. Khi đổi thiết bị, người dùng cần tạo lại các danh sách này. Phạm vi thử nghiệm chưa bao gồm đối soát tiền thật, hoàn tiền và điều phối nhiều kho.

Trong phạm vi đồ án, một lần mua hoàn tất khi đơn được giao và khách có thể đánh giá sản phẩm. Việc kết nối với ngân hàng và đơn vị vận chuyển bên ngoài nằm ngoài phạm vi kiểm chứng. Số liệu mô phỏng được dùng để đối chiếu nghiệp vụ, không dùng để dự báo doanh thu.

---

## 1.5. Cơ sở lý thuyết và lựa chọn công nghệ

Daisy có hai yêu cầu về thời điểm hoàn thành. Khi trả mã đơn, hệ thống phải bảo đảm số tiền và số lượng xuất kho đã được ghi nhất quán. Việc gửi thông báo có thể hoàn thành sau, miễn là sự kiện được lưu và có thể xử lý lại. Sự phân biệt này quyết định cách tổ chức các thành phần dưới đây.

@table Bảng 1.2. Vai trò và căn cứ lựa chọn công nghệ

| Công nghệ | Vai trò trong Daisy | Căn cứ lựa chọn |
| Go và Gin [10], [11] | Định tuyến HTTP, kiểm tra quyền và điều phối nghiệp vụ. | API và tiến trình nền dùng chung kiểu dữ liệu Go và quy tắc xử lý. Gin cho phép đặt kiểm tra chung trước các hàm nghiệp vụ. |
| React và TypeScript [13], [14] | Dựng giao diện và quản lý trạng thái giỏ, bộ lọc, đơn hàng. | Thẻ sản phẩm có thể dùng lại ở nhiều danh sách. Kiểu sinh từ OpenAPI giúp phát hiện sai lệch khi thay đổi hợp đồng. |
| PostgreSQL [17] | Lưu đơn, kho, thanh toán và sự kiện chờ gửi. | Giao dịch cho phép hoàn tác đồng thời các bước ghi. Khóa hàng và ràng buộc duy nhất kiểm soát mua đồng thời và gửi lặp. |
| Redis [18] | Lưu kết quả tra cứu và thứ hạng theo ngày. | Các bộ lọc trùng nhau có thể dùng lại kết quả. Phiên bản danh mục giúp loại dữ liệu cũ trước khi hết hạn. |
| RabbitMQ [19] | Chuyển sự kiện từ bộ phát đến bộ nhận. | Bộ nhận có thể xác nhận sau khi xử lý. Khi giao lại, cần kiểm soát tác động trùng ở phía ứng dụng. |
| Docker Compose [21] | Cấu hình dịch vụ, mạng và thứ tự khởi động. | Môi trường thử nghiệm có thể dùng cơ sở dữ liệu riêng và kiểm tra tình trạng dịch vụ trước khi chạy ứng dụng. |
| Prometheus [24] | Thu thập độ trễ, lỗi và số sự kiện đang chờ. | Chuỗi số liệu theo thời gian giúp phân biệt API phản hồi chậm với tiến trình nền tiêu thụ chậm. |

Chi phí của thiết kế này là phải vận hành thêm bộ đệm và hàng đợi. Đặc biệt, mở chi tiết sản phẩm có thể phát sinh thao tác ghi ngay cả khi đã tìm thấy sản phẩm trong Redis. Chương 3 đo riêng phần chi phí đó.
