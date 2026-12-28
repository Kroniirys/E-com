# Kiểm thử Daisy với k6 ngày 28/12/2026

## Phạm vi

Mã ứng dụng, Viewer và Docker Compose trùng với a116921 ngày 18/12/2026. So sánh bằng git diff a116921 9ac3d8d -- was viewer docker-compose.yml. Các tệp trong thư mục này chỉ dùng với môi trường thử độc lập. Không dùng tài khoản khách hàng hoặc cơ sở dữ liệu đang vận hành.

- Linux amd64 dùng chung. API Go và worker chạy trực tiếp trên máy với Go 1.27.5. PostgreSQL 17.12, Redis 7.4 và RabbitMQ 4.1 chạy trong Docker Compose. k6 v2.4.0 chạy trong container dùng mạng host.
- API lắng nghe tại 127.0.0.1 cổng 52485, bỏ qua Nginx. Bật bộ đệm. Không bật trình thu hồ sơ CPU trong khi đo. Mọi lượt đều dùng dữ liệu mẫu nhỏ, không chạy trên bộ 154 sản phẩm.
- Mỗi lượt bắt đầu từ một bản sao của cùng cơ sở dữ liệu mẫu. Bảng product_views, processed_events và outbox_events ban đầu trống. Các tiền tố broker được tách theo lượt. Dữ liệu đã có người mua, địa chỉ và đơn thử. Giỏ mua trống. Mỗi nhóm dùng cùng một máy cho dịch vụ và máy phát tải nên có thể chịu ảnh hưởng của tác vụ nền.
- Tệp r1-w1 là phép chạy thử để xác định tải và cách ghi mẫu. Sau khi k6 kết thúc, quá trình theo dõi phần tồn của phép thử đã được dừng trước khi cạn hàng chờ. Hai tệp này không tham gia tính số liệu báo cáo.

## Hai thí nghiệm

1. Tệp mix1 đến mix9 dùng mixed.js. Mỗi cấu hình chạy 60 giây, ba lượt cho mỗi số worker. Ba đợt có thứ tự 1–2–4, 2–4–1 và 4–1–2. Một kịch bản phát 750 yêu cầu xem chi tiết ghế Nordic mỗi giây với view=true. Kịch bản còn lại đặt mục tiêu một đơn COD mỗi giây, gồm thêm đèn Halo vào giỏ và xác nhận đơn. Mỗi lượt dùng một tài khoản thử cho luồng mua, tăng tồn đèn lên 2.000 để không cạn hàng. Đo p95 riêng cho GET chi tiết và POST tạo đơn. Không tính thời gian thêm giỏ vào p95 tạo đơn.
2. Tệp read01 đến read18 dùng detail60.js. Một worker, một sản phẩm ghế Nordic và một yêu cầu làm ấm ngoài lần đo. Ba mức 50, 250, 750 yêu cầu/giây, mỗi mức ba lần bật và ba lần tắt ghi. Từng lượt kéo dài 60 giây. Thứ tự mức tải và thứ tự bật tắt được ghi rõ trong repeat-read.sh.
3. Các tệp JSON chứa thống kê k6. Mỗi dòng CSV gốc gồm thời gian tương đối theo giây, tổng lượt xem của sản phẩm, số bản ghi outbox chưa phát của toàn hệ thống thử, số phiên PostgreSQL của cơ sở dữ liệu thử trừ phiên lấy mẫu, số đơn, tổng giây CPU tích lũy của API và worker, tổng RSS của các tiến trình đó tính theo MiB. Các cột cách nhau bằng ký tự |. Chu kỳ lấy mẫu khoảng một giây cộng thời gian chạy truy vấn.

## Đọc kết quả

Chạy python3 summarize.py trong thư mục này để tạo lại summary.csv. Tập lệnh kiểm tra số đơn thành công với chênh lệch số đơn trong PostgreSQL và dừng nếu có kiểm tra HTTP thất bại. Chỉ tính các tệp mix và read đủ thời gian. Không cộng dữ liệu các phiên bản trước.

- detail là số yêu cầu xem thực thi. Trong phép đo hỗn hợp, một đơn thành công có hai yêu cầu HTTP. Các phép kiểm tra giỏ và tạo đơn phải đạt trước khi dùng phép trừ này.
- missing là số yêu cầu xem thực thi trừ số lượt đã ghi khi bật view. dropped là số vòng k6 không phát được đúng lịch, khác với lỗi HTTP và ghi thiếu. Khi tắt ghi, cột missing không có ý nghĩa. Các thời điểm biên có thể phát sinh thêm một lượt.
- CPU là mức trung bình trong khoảng từ mẫu đầu tới mẫu gần giây 60 nhất, 100% tương ứng một lõi. Các giá trị RSS và kết nối là cực đại quan sát trong khoảng đó. RSS có thể tính trùng trang dùng chung. Không bao gồm CPU và RSS của PostgreSQL, RabbitMQ, Redis hay bộ phát tải.
- pending_max là cực đại quan sát của số dòng outbox chưa đánh dấu phát. pending_end là mẫu cuối, sau khoảng 10 giây theo dõi bổ sung cho tải hỗn hợp. Kịch bản chỉ đọc dừng theo dõi khi số chờ bằng 0 hoặc hết 10 mẫu bổ sung. Không xem số này là độ dài hàng RabbitMQ hay độ trễ thông báo tới khách.
- Báo cáo dùng trung vị của ba phân vị p95 theo lượt, không tính p95 gộp. Dữ liệu chỉ áp dụng cho cấu hình và thời gian đo đã nêu.

## Tái lập

Sao chép các tệp .js, .py và .sh sang thư mục thử mới để tránh ghi đè minh chứng. Dùng Docker Compose với tên dự án daisy28check và database daisy28_test tại cổng 52481, Redis tại 52482, RabbitMQ tại 52483. Tạo database mẫu daisy_template trong cùng PostgreSQL từ bản seed v6 có một địa chỉ của người mua thử và hai SKU BASE-CHAIR, BASE-LAMP. Không để kết nối khác tới bản mẫu. Bộ chạy dùng createdb để tạo bản sao riêng, không xóa database cũ.

Đặt DAISY_BIN tới thư mục chứa api và worker đã biên dịch. Nạp cấu hình cục bộ, gồm thông tin tài khoản mua thử SEED_CUSTOMER_EMAIL, SEED_CUSTOMER_PASSWORD, POSTGRES_DB, DATABASE_URL, REDIS_URL, RABBITMQ_URL, AUTH_JWT_SECRET, HTTP_ADDR và ALLOWED_ORIGINS cho địa chỉ http://127.0.0.1:18126. Giữ bí mật ngoài kho mã. Chạy bash repeat-mix.sh rồi bash repeat-read.sh, sau cùng chạy python3 summarize.py. Kiểm tra phiên bản ảnh grafana/k6:latest trước khi chạy để dùng cùng v2.4.0. Các tập lệnh dành cho máy Linux có Docker, Python 3 và quyền đọc /proc của các tiến trình thử.

## Đối chiếu độc lập

database-check.txt ghi kết quả truy vấn lại từng cơ sở dữ liệu sau khi worker đã dừng. Cột lần lượt là tên cơ sở dữ liệu, tổng lượt trong product_views, số bản ghi product.viewed, số dòng outbox chưa phát và tổng số đơn. mixed0_test tương ứng mix1, các lượt khác tính tương tự. Có 62 đơn ban đầu ở mỗi bản sao. Số chờ trong bảng báo cáo lấy ở mẫu CSV cuối cùng theo quy ước trên. Trước khi tiến trình worker dừng hẳn, nó vẫn có thể chuyển thêm sự kiện sau thời điểm lấy mẫu cuối.

Chín lượt hỗn hợp có 352.976 yêu cầu đã phát, bao gồm 351.938 yêu cầu xem và 1.038 yêu cầu để tạo 519 đơn. Trong đó có 342.031 lượt xem được ghi và 342.031 sự kiện product.viewed. Tỷ lệ ghi thiếu tính trên số GET xem sản phẩm đã phát, không cộng các vòng k6 chưa khởi chạy. Đây là tỷ lệ chung theo số yêu cầu thực tế, không phải trung bình của chín tỷ lệ.
