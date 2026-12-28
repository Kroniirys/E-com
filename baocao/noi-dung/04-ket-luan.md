# KẾT LUẬN

Đồ án đã xây dựng Daisy cho một cửa hàng nội thất và thiết bị gia dụng, từ lúc khách tìm sản phẩm đến khi nhận hàng và gửi đánh giá. Qua quá trình triển khai, vấn đề quan trọng nhất là giữ cho thông tin khách nhìn thấy, số lượng trong kho và trạng thái đơn hàng nhất quán với nhau, kể cả khi giá thay đổi hoặc kết nối bị gián đoạn.

Ở phía khách hàng, Daisy hỗ trợ tìm kiếm theo nhóm sản phẩm, lọc theo giá và tình trạng còn hàng, xem nhiều góc chụp và kiểm tra ưu đãi trước khi đặt. Hai mục Xu hướng và Bán chạy giúp khách phân biệt sản phẩm được quan tâm nhiều với sản phẩm thực sự được mua, giao và thanh toán. Ở phía quản trị, lịch sử đơn và nhật ký biến động kho cho phép người vận hành truy lại nguyên nhân thay đổi số lượng của từng mặt hàng.

Kết quả kỹ thuật nổi bật của đồ án là cách xử lý khi khách đã xác nhận mua nhưng chưa nhận được phản hồi. Daisy kiểm tra lại phiên bản giỏ và báo giá trước khi tạo đơn. Nếu giao dịch đã hoàn tất, lần gửi lại cùng nội dung và khóa yêu cầu sẽ trả về đơn đã tạo. Trong các ca kiểm thử, hệ thống chỉ trừ kho một lần và chỉ ghi nhận một lượt chuyển đổi cho phiên giỏ đó [4], [28].

Đơn mua đèn bàn Halo cho thấy cách các chức năng liên kết với nhau. Từ giá bán 890.000 đồng, ưu đãi 89.000 đồng và phí giao hàng 30.000 đồng, số tiền khách xác nhận là 831.000 đồng. Giá trị này khớp với số tiền hiển thị cho quản trị viên sau khi giao hàng. Người mua sau đó có thể đánh giá chính sản phẩm đã nhận [27].

Phạm vi một cửa hàng và dữ liệu mẫu giúp kiểm tra những quy tắc cụ thể, nhưng chưa phản ánh đầy đủ hành vi người mua. Khi nhiều khách cùng truy cập, một số lượt xem chưa được ghi nhận. Vì vậy, thứ hạng theo lượt xem cần được diễn giải thận trọng. Việc đối soát với ngân hàng và xử lý hoàn tiền cũng chưa được kiểm chứng.

Hướng phát triển trước mắt là giúp khách tìm lại đơn khi đổi thiết bị, bổ sung thông số kích thước để chọn đồ theo không gian và hoàn thiện quy trình thanh toán. Hiệu quả của các thay đổi cần được đánh giá qua những nhiệm vụ thực tế như chọn được sản phẩm phù hợp, xác nhận đúng số tiền và tự tra cứu đơn sau khi mua.
