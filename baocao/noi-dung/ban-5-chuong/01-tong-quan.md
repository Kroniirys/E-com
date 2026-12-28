# CHƯƠNG 1. TỔNG QUAN VÀ BÀI TOÁN

## 1.1. Bài toán cửa hàng

Daisy phục vụ quy trình bán hàng cho một cửa hàng. Khách tìm sản phẩm theo tên hoặc SKU, lọc theo danh mục và xem thông tin giá, ảnh, tồn kho. Sau khi đăng nhập, khách có thể lưu địa chỉ, thêm sản phẩm vào giỏ và tạo đơn. Quản trị viên theo dõi đơn, cập nhật tình trạng xử lý và kiểm tra biến động tồn kho.

Giỏ là bản ghi ý định mua. Tại thời điểm đặt hàng, hệ thống kiểm lại sản phẩm, số lượng và tổng tiền. Đơn được tạo với thông tin chụp tại thời điểm giao dịch để khách vẫn đọc đúng giá và địa chỉ đã dùng khi danh mục thay đổi về sau. Việc gửi lại yêu cầu đặt hàng phải được nhận diện để tránh tạo đơn và trừ kho lần hai [2].

## 1.2. Tác nhân và phạm vi

@table Bảng 1.1. Tác nhân và quyền chính
| Tác nhân | Chức năng |
| Khách vãng lai | Xem danh mục, chi tiết sản phẩm, đánh giá công khai và đăng ký tài khoản. |
| Khách hàng | Quản lý hồ sơ và địa chỉ của mình, thao tác giỏ, đặt và theo dõi đơn, hủy đơn khi đủ điều kiện, đọc thông báo và đánh giá sản phẩm đã nhận. |
| Quản trị viên | Quản lý người dùng, sản phẩm, danh mục, kho, đơn, coupon và đánh giá. Xem tổng quan và monitor. |

Worker xử lý tác vụ nền sau khi nghiệp vụ đã ghi nhận sự kiện. Quyền truy cập API thuộc về người dùng theo vai trò và quan hệ sở hữu tài nguyên.

## 1.3. Ranh giới đồ án

Daisy phục vụ một cửa hàng với một nguồn tồn kho. Khách có thể thanh toán khi nhận hàng (COD) hoặc thử thanh toán qua cổng mô phỏng. Hệ thống lưu danh sách yêu thích và lịch sử xem trong trình duyệt theo tài khoản hoặc phiên khách. Khi đổi thiết bị, người dùng cần tạo lại các danh sách này. Phạm vi thử nghiệm chưa bao gồm đối soát tiền thật, hoàn tiền và điều phối nhiều kho.
