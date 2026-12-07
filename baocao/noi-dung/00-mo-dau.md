# MỞ ĐẦU

## Lý do chọn đề tài

Khi mua nội thất và thiết bị gia dụng qua web, khách hàng cần xem được hình ảnh, biết sản phẩm còn hàng, hiểu tổng chi phí và theo dõi đơn sau khi đặt. Ở phía quản trị, các thao tác cập nhật kho, xác nhận đơn và theo dõi giao hàng cần dựa trên cùng một trạng thái. Chênh lệch giữa giỏ hàng, tồn kho và đơn hàng có thể tạo đặt hàng sai hoặc khiến khách gửi lại cùng yêu cầu khi phản hồi bị gián đoạn.

Đồ án xây dựng Daisy, một website thương mại điện tử cho cửa hàng nội thất và thiết bị gia dụng. Hệ thống ghép luồng mua hàng với công cụ quản trị cửa hàng, xử lý thông báo và theo dõi trạng thái dịch vụ. Phạm vi một cửa hàng giúp tập trung vào các vấn đề có thể kiểm chứng, như chống tạo đơn trùng, hoàn kho khi hủy và phân quyền trên tài nguyên.

## Mục tiêu và cách thực hiện

Mục tiêu thứ nhất là hoàn thành hành trình từ tìm sản phẩm đến nhận hàng và đánh giá. Mục tiêu thứ hai là bảo toàn dữ liệu tiền, tồn kho và trạng thái đơn trước các tình huống lặp yêu cầu, thiếu hàng hoặc thanh toán thử thất bại. Mục tiêu thứ ba là cung cấp cách quan sát API, cache và worker trong khi chạy thử.

Quá trình thực hiện đi từ phân tích yêu cầu, thiết kế dữ liệu và API đến triển khai Viewer, WAS và worker. Kết quả được đối chiếu qua kiểm thử đơn vị, tích hợp, trình duyệt và thực nghiệm tải local. Báo cáo phân biệt kết quả kiểm chứng ở từng đợt với minh họa giao diện ở bản Daisy hiện tại [1], [4], [5].

## Bố cục

Chương 1 xác định bài toán, tác nhân và phạm vi. Chương 2 trình bày các cơ chế kỹ thuật dùng trong hệ thống. Chương 3 mô tả yêu cầu, kiến trúc, dữ liệu và thiết kế luồng. Chương 4 trình bày kết quả triển khai và giao diện. Chương 5 đối chiếu kết quả thực nghiệm với mục tiêu đồ án.
