# CHƯƠNG 5. KIỂM THỬ VÀ ĐÁNH GIÁ

## 5.1. Phương pháp kiểm thử

Kiểm thử đơn vị tập trung vào quy tắc tính tiền, trạng thái và xử lý dữ liệu. Kiểm thử tích hợp kiểm giao dịch và tương tác với PostgreSQL, Redis và broker. Kiểm thử trình duyệt đi qua các thao tác của khách và quản trị viên. Kiểm thử trên Docker bổ sung tình huống chạy lại, phục hồi dịch vụ, lưu trạng thái và chuyển tiếp yêu cầu qua Nginx [4].

@table Bảng 5.1. Ca kiểm thử đại diện và bằng chứng
| Ca thử | Điều kiện nghiệm thu | Kết quả ghi nhận |
| Phân quyền và sở hữu | Customer bị từ chối tại API Admin, tài nguyên riêng được kiểm tra chủ sở hữu. | Đạt trong kiểm thử tích hợp và nhóm negative [4], [6]. |
| Gửi checkout lặp | Gửi cùng yêu cầu vẫn chỉ có một đơn và một lần trừ kho. | Đạt trên lượt tích hợp và smoke [4], [6]. |
| Hủy đơn và thiếu hàng | Hủy hợp lệ hoàn kho một lần. Khi thiếu hàng không ghi một phần đơn. | Đạt trong kiểm thử kho, rollback và smoke [4], [6]. |
| Thử lại thanh toán | Lượt thất bại vẫn cho phép thử lại. Lượt thành công xác nhận đơn. | Đạt trong smoke mô phỏng [6]. |
| Review và thông báo | Review đủ điều kiện sau giao. Thông báo xử lý và đọc theo tài khoản. | Đạt theo hồi quy nghiệp vụ và smoke [4], [6]. |
| Monitor thiếu nguồn | Hiện cảnh báo thiếu mẫu và phục hồi cập nhật khi nguồn trở lại. | Đạt ở lượt kiểm monitor local [5]. |

Các kết quả Phase 06 ngày 30/11/2026 ghi nhận 21 kiểm thử Go unit/race, 42 kiểm thử tích hợp, 13 kiểm thử Viewer và 5 đặc tả E2E native. Các nhóm phản ánh snapshot Phase 06 được ghi trong báo cáo nghiệm thu, trước các lượt bổ sung monitor và giả lập. Giao diện Daisy hiện tại được kiểm riêng bằng dữ liệu catalog mẫu và snapshot monitor [4], [5], [6].
---
## 5.2. Kiểm thử bằng bộ giả lập

@table Bảng 5.2. Kết quả trên Docker test ngày 01/12/2026
| Chế độ | Kết quả ghi nhận |
| Smoke hỗn hợp | 10 lượt kịch bản đạt, 131 request, 6 đơn, 8 phản hồi lỗi đúng dự kiến và 0 lỗi kịch bản ngoài dự kiến. |
| Continuous, lượt cuối | 300 request, 4 lượt giữ chỗ tạo đơn, 2 chuỗi bị ngắt khi hết thời lượng và 0 lỗi kịch bản ngoài dự kiến. |
| Đối chiếu sau các lượt | 32 đơn gồm 20 giao thành công và 12 đơn hủy. Kho khớp nhật ký. Có 144 thông báo, 32 thông báo đã đọc. |

Smoke bao gồm duyệt catalog, COD và hủy, COD và giao, thử lại thanh toán mô phỏng và lỗi đầu vào hoặc phân quyền có chủ đích. Continuous kết thúc theo thời lượng hoặc tín hiệu dừng. Báo cáo đếm riêng chuỗi chưa hoàn thành. Giới hạn tạo đơn đếm lượt bắt đầu, vì vậy khi dừng giữa chừng cần đối chiếu cơ sở dữ liệu để biết số đơn đã ghi [6].

@figure phan-bo-don-gia-lap.png Hình 5.1. Phân bố 32 đơn sau các lượt chạy giả lập [6]

## 5.3. Hiệu năng và khả năng phục hồi

@table Bảng 5.3. Mẫu kết quả k6 trên môi trường local Phase 06
| Kịch bản | VU | Request/s | p95 (ms) |
| Catalog, cache đã ấm | 50 | 493,01 | 3,90 |
| Checkout | 100 | 859,02 | 50,79 |
| Hỗn hợp | 100 | 943,36 | 15,01 |

Benchmark ngày 30/11/2026 chạy trên host dùng chung, 8 CPU logic, khoảng 23,2 GiB RAM. Các kịch bản đại diện trên kéo dài 20 giây cho mỗi lượt, với số người dùng ảo (VU) theo bảng. Lượt cuối quan sát đỉnh 14.553 sự kiện chưa chuyển và khoảng 64,20 giây để xả sau tải. Thực nghiệm cho thấy API vẫn tiếp nhận giao dịch trong khi hàng đợi có thể tích tụ. Số đo chỉ mô tả điều kiện thử [8].
---
## 5.4. Đánh giá và giới hạn

Đồ án đạt mục tiêu kết nối cửa hàng và quản trị qua một vòng đời đơn hàng hoàn chỉnh. Kiểm thử lặp yêu cầu và kiểm kho giúp đối chiếu tính nhất quán quan trọng nhất. Worker và monitor cho phép quan sát khác biệt giữa tốc độ ghi giao dịch và tốc độ chuyển thông báo. Bản phục hồi từ sao lưu đã được kiểm với số lượng bản ghi, đối chiếu nội dung và trạng thái sẵn sàng của ứng dụng trong đợt Phase 06 [4].

Phạm vi kiểm chứng là môi trường local và dữ liệu mẫu. Từ kết quả k6 chưa thể suy ra năng lực vận hành lâu dài. Monitor có thể không cập nhật khi phụ thuộc xác thực gặp sự cố, lúc đó Viewer hiển thị cảnh báo và thời điểm của lần lấy dữ liệu cuối nếu đã có. Ảnh và thống kê trong báo cáo gắn với từng lượt kiểm theo tài liệu tham khảo.

# KẾT LUẬN

Daisy triển khai các chức năng cốt lõi của cửa hàng nội thất và thiết bị gia dụng, từ duyệt sản phẩm đến xử lý đơn và thông báo. Các quyết định chính gồm giữ giao dịch đặt hàng trong PostgreSQL, xử lý sự kiện nền qua outbox và cung cấp một monitor trong khu vực quản trị. Bộ giả lập giúp trình diễn lại nghiệp vụ và đối chiếu kết quả bằng dữ liệu tách biệt.

Những hướng phát triển phù hợp gồm nâng cao tìm kiếm tiếng Việt, mở rộng quản lý biến thể sản phẩm và cải thiện tốc độ xả outbox khi có nhiều giao dịch. Tích hợp thanh toán thực và hoàn tiền cần thiết kế nghiệp vụ, kiểm chứng bảo mật và kiểm thử riêng trước khi đưa vào sử dụng.
