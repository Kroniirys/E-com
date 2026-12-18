# MỞ ĐẦU

## Lý do chọn đề tài

Khi mua nội thất và thiết bị gia dụng qua web, khách hàng cần xem được hình ảnh, biết sản phẩm còn hàng, hiểu tổng chi phí và theo dõi đơn sau khi đặt. Ở phía quản trị, các thao tác cập nhật kho, xác nhận đơn và theo dõi giao hàng cần dựa trên cùng một trạng thái. Chênh lệch giữa giỏ hàng, tồn kho và đơn hàng có thể tạo đặt hàng sai hoặc khiến khách gửi lại cùng yêu cầu khi phản hồi bị gián đoạn.

Đồ án xây dựng Daisy, một website thương mại điện tử cho cửa hàng nội thất và thiết bị gia dụng. Hệ thống ghép luồng mua hàng với công cụ quản trị cửa hàng, xử lý thông báo và theo dõi trạng thái dịch vụ. Phạm vi một cửa hàng giúp tập trung vào các vấn đề có thể kiểm chứng, như chống tạo đơn trùng, hoàn kho khi hủy và phân quyền trên tài nguyên.

## Mục tiêu và cách thực hiện

Đồ án đặt ra ba mục tiêu có thể kiểm chứng. Khách phải hoàn tất được một lượt mua từ tìm sản phẩm đến đánh giá sau giao hàng. Nếu khách gửi lại yêu cầu vì mất kết nối, hệ thống chỉ tạo một đơn và trừ kho một lần. Khi thông báo chậm, quản trị viên cần xác định được giao dịch đã ghi thành công hay sự kiện còn chờ chuyển.

Để kiểm tra các mục tiêu này, nhóm chức năng mua hàng được thử trên trình duyệt, dữ liệu đơn được đối chiếu với nhật ký kho, còn quá trình chuyển sự kiện được theo dõi qua số bản ghi chờ xử lý. Các phép đo tải và kiểm thử chức năng được ghi theo từng đợt để tránh gán kết quả của phiên bản cũ cho phiên bản mới [4], [6], [8], [28].

## Bố cục

Chương 1 xác định bài toán, tác nhân và phạm vi. Chương 2 trình bày các cơ chế kỹ thuật dùng trong hệ thống. Chương 3 mô tả yêu cầu, kiến trúc, dữ liệu và thiết kế luồng. Chương 4 trình bày kết quả triển khai và giao diện. Chương 5 đối chiếu kết quả thực nghiệm với mục tiêu đồ án.
