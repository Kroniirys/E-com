# KẾT LUẬN

Đồ án đã xây dựng Daisy cho một cửa hàng nội thất và thiết bị gia dụng, từ lúc khách tìm sản phẩm đến khi nhận hàng và gửi đánh giá. Qua quá trình triển khai, vấn đề quan trọng nhất là giữ cho thông tin khách nhìn thấy, số lượng trong kho và trạng thái đơn hàng nhất quán với nhau, kể cả khi giá thay đổi hoặc kết nối bị gián đoạn.

Ở phía khách hàng, Daisy hỗ trợ tìm kiếm theo nhóm sản phẩm, lọc theo giá và tình trạng còn hàng, xem nhiều góc chụp và kiểm tra ưu đãi trước khi đặt. Hai mục Xu hướng và Bán chạy giúp khách phân biệt sản phẩm được quan tâm nhiều với sản phẩm thực sự được mua, giao và thanh toán. Ở phía quản trị, lịch sử đơn và nhật ký biến động kho cho phép người vận hành truy lại nguyên nhân thay đổi số lượng của từng mặt hàng.

Kết quả kỹ thuật nổi bật của đồ án là cách xử lý khi khách đã xác nhận mua nhưng chưa nhận được phản hồi. Daisy kiểm tra lại phiên bản giỏ và báo giá trước khi tạo đơn. Nếu giao dịch đã hoàn tất, lần gửi lại cùng nội dung và khóa yêu cầu sẽ trả về đơn đã tạo. Trong các ca kiểm thử, hệ thống chỉ trừ kho một lần và chỉ ghi nhận một lượt chuyển đổi cho phiên giỏ đó [4], [28].

Đo tải trên phiên bản có ghi lượt xem cho thấy thời gian trả kết quả và khả năng xử lý nền cần được đánh giá riêng. Ở mức 750 yêu cầu/giây, p95 của API chi tiết sản phẩm đạt 2,04 ms khi bật ghi. Tuy nhiên, số sự kiện chờ phát lên tới 7.289 và cần thêm khoảng 20 giây để trở về 0. Phép đo xác định được giới hạn của cấu hình một worker trong điều kiện thử nghiệm [29].

Trong phạm vi đồ án, các phép thử đã kiểm chứng những luồng nghiệp vụ chính trên dữ liệu mẫu. Thời gian thử tải còn ngắn, môi trường đo dùng chung và thanh toán trực tuyến mới được mô phỏng. Vì vậy, kết quả hiện có chưa đủ để xác định khả năng phục vụ liên tục của hệ thống hoặc mức cải thiện doanh số từ các tính năng gợi ý và ưu đãi.

Ưu tiên tiếp theo là bảo đảm khách có thể khôi phục giao dịch khi đổi thiết bị và hạn chế ảnh hưởng của lượt xem đến thông báo đơn. Cần kiểm chứng phương án tách luồng sự kiện bằng tải hỗn hợp kéo dài. Trước khi nhận thanh toán thực tế, hệ thống cần có cơ chế đối soát và hoàn tiền, kể cả khi kết quả từ nhà cung cấp đến trễ hoặc bị gửi lặp.
