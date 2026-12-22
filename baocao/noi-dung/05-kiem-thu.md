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

Đợt nghiệm thu ngày 30/11/2026 ghi nhận 42 ca tích hợp và 13 ca kiểm thử giao diện [4]. Sau khi bổ sung xếp hạng, ưu đãi và thống kê giỏ hàng, bộ kiểm thử ngày 18/12/2026 có thêm các điều kiện về thứ tự sự kiện, số loại sản phẩm và yêu cầu lặp. Mục 5.4 trình bày kết quả của lần chạy này [28].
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
## 5.4. Kiểm chứng các chức năng bổ sung

Ngày 18/12/2026, nhóm kiểm thử chạy API và worker trên môi trường cục bộ với PostgreSQL, Redis và RabbitMQ. Mỗi lượt kiểm thử tích hợp sử dụng lược đồ riêng. Trình duyệt Chromium thực hiện các thao tác mua hàng và quản trị qua giao diện. Bảng 5.4 tổng hợp kết quả theo từng loại bằng chứng [28].

@table Bảng 5.4. Kết quả kiểm thử ngày 18/12/2026
| Phạm vi | Nội dung đối chiếu | Kết quả |
| Danh mục | So sánh mã sản phẩm, giá và đường dẫn ảnh với dữ liệu nguồn. Kiểm tra mã băm SHA-256 của từng ảnh. | 154 sản phẩm, 14 danh mục và 301 ảnh khớp dữ liệu mẫu. |
| Giao diện | Kiểm tra bộ lọc trên URL, thư viện ảnh, phiên đăng nhập và cách xử lý lỗi. | 23/23 ca đạt trong 8 tệp kiểm thử. |
| Tích hợp | Kiểm tra giao dịch, quyền truy cập, giỏ hàng, mã ưu đãi, xếp hạng và xử lý sự kiện. | 47/47 ca đạt trên các dịch vụ thử nghiệm. |
| Trình duyệt | Thử đăng nhập, mua hàng, thanh toán mô phỏng, quản trị và đọc thông báo. | 7/7 ca đạt trong 6 tệp Playwright. |

**Kiểm tra yêu cầu lặp.** Ca TestDiscovery tạo giỏ có một sản phẩm và thử mã combo. Máy chủ từ chối mã. Sau khi thêm sản phẩm thứ hai, phép tính thử trả về mức giảm dương. Ca thử gửi hai lần cùng yêu cầu đặt hàng với một khóa lũy đẳng. Bảng tổng quan ghi nhận một phiên giỏ và một lượt chuyển đổi.

**Kiểm tra xếp hạng.** Hai sản phẩm lần lượt có tổng lượt xem là 3 và 2. Worker nhận tiếp giá trị cũ là 1 cho sản phẩm đầu và nhận lại giá trị 2 cho sản phẩm sau. Kết quả vẫn có hai sản phẩm, sản phẩm đầu giữ vị trí cao nhất. Ca thử kiểm tra thứ tự khi bản tin cũ hoặc trùng lặp đến sau.

Các phép thử dùng giá và tồn kho mô phỏng. Kết quả xác nhận hành vi của phần mềm trong các tình huống đã chạy. Hiệu quả kinh doanh của mã giảm giá và chất lượng gợi ý cần được đánh giá bằng dữ liệu hành vi thực tế.
---
## 5.5. Đánh giá và giới hạn

Kết quả cho thấy cần đo riêng thời gian khách nhận phản hồi và thời gian xử lý hết sự kiện. Trong đợt đo ngày 30/11, kịch bản đặt hàng có p95 là 50,79 ms, nghĩa là khoảng 95% thời gian phản hồi đo được nằm dưới hoặc bằng mức này. Trong cùng đợt thử tải, hàng đợi có lúc đạt 14.553 sự kiện. Một đơn có thể đã được ghi thành công trong khi thông báo vẫn đang chờ chuyển [8].

Mỗi lượt đo kéo dài 20 giây trên máy dùng chung. Lần đo đó diễn ra trước khi bổ sung ghi nhận lượt xem, nên chưa cho biết chi phí của luồng mới. Để đánh giá tác động, cần chạy lại cùng cấu hình với hai nhóm yêu cầu mở chi tiết sản phẩm, lần lượt tắt và bật ghi lượt xem. Các chỉ số cần so sánh gồm p95, tỷ lệ lỗi, số sự kiện tồn đọng và thời gian xử lý hết hàng đợi.
---
# KẾT LUẬN

Đồ án đã xây dựng Daisy cho một cửa hàng nội thất và thiết bị gia dụng, từ lúc khách tìm sản phẩm đến khi nhận hàng và gửi đánh giá. Qua quá trình triển khai, vấn đề quan trọng nhất là giữ cho thông tin khách nhìn thấy, số lượng trong kho và trạng thái đơn hàng nhất quán với nhau, kể cả khi giá thay đổi hoặc kết nối bị gián đoạn.

Ở phía khách hàng, Daisy hỗ trợ tìm kiếm theo nhóm sản phẩm, lọc theo giá và tình trạng còn hàng, xem nhiều góc chụp và kiểm tra ưu đãi trước khi đặt. Hai mục Xu hướng và Bán chạy giúp khách phân biệt sản phẩm được quan tâm nhiều với sản phẩm thực sự được mua, giao và thanh toán. Ở phía quản trị, lịch sử đơn và nhật ký biến động kho cho phép người vận hành truy lại nguyên nhân thay đổi số lượng của từng mặt hàng.

Kết quả kỹ thuật nổi bật của đồ án là cách xử lý khi khách đã xác nhận mua nhưng chưa nhận được phản hồi. Daisy kiểm tra lại phiên bản giỏ và báo giá trước khi tạo đơn. Nếu giao dịch đã hoàn tất, lần gửi lại cùng nội dung và khóa yêu cầu sẽ trả về đơn đã tạo. Trong các ca kiểm thử, hệ thống chỉ trừ kho một lần và chỉ ghi nhận một lượt chuyển đổi cho phiên giỏ đó [4], [28].

Việc tách xử lý thông báo khỏi giao dịch đặt hàng giúp Daisy tiếp tục chuyển các sự kiện đã lưu sau khi kết nối được khôi phục. Tuy vậy, một đơn được ghi thành công vẫn có thể đi kèm thông báo đến muộn. Kết quả thử tải ở Chương 5 cho thấy cần theo dõi cả thời gian phản hồi của API và thời gian từ lúc tạo đơn đến khi thông báo xuất hiện trong tài khoản khách hàng [8].

Trong phạm vi đồ án, các phép thử đã kiểm chứng những luồng nghiệp vụ chính trên dữ liệu mẫu. Thời gian thử tải còn ngắn, môi trường đo dùng chung và thanh toán trực tuyến mới được mô phỏng. Vì vậy, kết quả hiện có chưa đủ để xác định khả năng phục vụ liên tục của hệ thống hoặc mức cải thiện doanh số từ các tính năng gợi ý và ưu đãi.

Hướng phát triển ưu tiên là tổ chức các đợt thử tải kéo dài với cùng cấu hình, so sánh chi phí ghi nhận lượt xem và đo thời gian xử lý hết sự kiện sau khi dịch vụ phục hồi. Trước khi tích hợp cổng thanh toán thực tế, cần bổ sung quy trình đối soát, hoàn tiền và xử lý giao dịch chưa rõ kết quả. Về trải nghiệm mua sắm, có thể mở rộng tìm kiếm tiếng Việt không dấu và đánh giá chất lượng gợi ý qua tỷ lệ thêm vào giỏ và hoàn tất đơn hàng.
