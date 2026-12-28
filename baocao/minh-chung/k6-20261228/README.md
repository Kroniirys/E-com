# Kiểm chứng hiệu năng ngày 28/12/2026

Bản ứng dụng a116921 ngày 18/12. Đã đối chiếu bằng git diff a116921 HEAD -- was viewer docker-compose.yml tại HEAD a310430. Máy Linux amd64 dùng chung, Go 1.27.5, k6 2.4.0, Docker Compose chạy PostgreSQL 17.12, Redis 7.4, RabbitMQ 4.1. Một API và một worker chạy trực tiếp trên máy, bật bộ đệm. Cơ sở dữ liệu thử riêng, dùng dữ liệu seed demo và một ghế BASE-CHAIR. Không dùng toàn bộ catalog 154 sản phẩm.

## Cách đọc

- Tên tệp gồm tốc độ mục tiêu và giá trị tham số view. Mỗi tổ hợp chạy 20 giây một lần. Hai đợt chạy gồm 50 rồi 250 và sau đó 750 yêu cầu/giây. Luôn tắt trước, bật sau. Trước mỗi lần chạy có một yêu cầu làm ấm không ghi lượt xem.
- detail.js kiểm tra HTTP 200 và mã sản phẩm. JSON lưu các chỉ số k6. Đọc http_req_duration.values để lấy med và p(95) theo mili giây. Không ghi nhận vòng lặp bị bỏ.
- CSV phân cách bằng dấu |, lần lượt là thời điểm UTC, tổng lượt xem trong PostgreSQL, tổng sự kiện product.viewed và số chưa có published_at của sản phẩm. Lấy chênh lệch mẫu cuối và đầu cho hai tổng. Đỉnh là giá trị lớn nhất quan sát được tại cột cuối. Không dùng số này để báo độ dài hàng RabbitMQ.
- Tệp .redis là điểm xếp hạng ngày của mã trong product.txt sau mỗi lượt. Tệp đầu trống vì ghế chưa có điểm. Giá trị cuối 21.001 bằng tổng số yêu cầu bật ghi. Mẫu cuối không đo độ trễ từng bản tin.
- Các mốc của Hình 3.10 dùng 750-true.csv. Mẫu 07:23:37,382 có 7.289 sự kiện chờ. Mẫu 07:23:57,716 về 0. Hai mốc cách khoảng 20,3 giây.

## Đo lại

Chỉ chạy trong môi trường thử tách biệt. Cấu hình PostgreSQL với database daisy28_test, tài khoản ecom và tên dự án Compose daisy28check. Khởi tạo lược đồ v6, seed dữ liệu demo và chạy API tại 127.0.0.1:52485 cùng worker kết nối chung PostgreSQL, Redis và RabbitMQ. Dùng Linux, Docker và ảnh grafana/k6 phiên bản 2.4.0. Chạy bash repeat.sh để lưu kết quả mới vào thư mục repeat riêng. Tập lệnh giả định sản phẩm thử không được truy cập từ nơi khác. Không chạy trên cửa hàng đang phục vụ khách.
