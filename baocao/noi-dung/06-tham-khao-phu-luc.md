# TÀI LIỆU THAM KHẢO

[1] Daisy. Kho mã dự án, revision 7e0edc6. Manifest backend và frontend, migration, hợp đồng OpenAPI và cấu hình Docker. https://github.com/Kroniirys/E-com/tree/7e0edc6

[2] Daisy. Kiến trúc, mô hình dữ liệu, yêu cầu, vòng đời đơn và hợp đồng sự kiện. Thư mục docs của kho dự án, các tài liệu architecture, erd, requirements, order-payment-state-machine và events.

[3] Daisy. Cấu hình CLI và TOML, hướng dẫn chạy và bàn giao. Tài liệu configuration và handover trong thư mục docs của kho dự án.

[4] Daisy. Báo cáo kiểm thử tổng hợp và ma trận nghiệm thu Phase 06, ngày 30/11/2026. Tài liệu testing-report, acceptance-matrix và bộ minh chứng phase-06 trong kho dự án.

[5] Daisy. Tài liệu monitor thống nhất và minh chứng kiểm sự cố nguồn dữ liệu/thao tác trình duyệt. Tài liệu monitoring và bộ minh chứng monitoring trong kho dự án.

[6] Daisy. Báo cáo smoke, continuous và đối chiếu cơ sở dữ liệu của bộ giả lập, ngày 01/12/2026. Bộ minh chứng simulator và hướng dẫn trong kho dự án.

[7] Amazon.com. Amazon Berkeley Objects (ABO), bộ ảnh và siêu dữ liệu. Bản ghi công, giấy phép và nguồn gốc của tập con được lưu tại data/catalog trong kho Daisy. https://amazon-berkeley-objects.s3.amazonaws.com/index.html

[8] Daisy. Báo cáo và dữ liệu k6 Phase 06, ngày 30/11/2026. Tài liệu benchmark-report và bộ minh chứng phase-06 trong kho dự án.

---
## Tài liệu chính thức về công nghệ

[9] OpenAPI Initiative. OpenAPI Specification. https://spec.openapis.org/oas/v3.0.3

[10] The Go Authors. Documentation. https://go.dev/doc/

[11] Gin. Documentation. https://gin-gonic.com/en/docs/

[12] GORM. Transactions. https://gorm.io/docs/transactions.html

[13] React. Quick Start. https://react.dev/learn

[14] Microsoft. The TypeScript Handbook. https://www.typescriptlang.org/docs/handbook/intro.html

[15] Vite. Getting Started. https://vite.dev/guide/

[16] Tailwind CSS. Styling with utility classes. https://tailwindcss.com/docs/styling-with-utility-classes

[17] PostgreSQL Global Development Group. PostgreSQL 17, Transactions. https://www.postgresql.org/docs/17/tutorial-transactions.html

[18] Redis. Redis cache-aside. https://redis.io/docs/latest/develop/use-cases/cache-aside/

[19] RabbitMQ. Consumer Acknowledgements and Publisher Confirms. https://www.rabbitmq.com/docs/confirms

[20] Jones, M., Bradley, J. và Sakimura, N. JSON Web Token, RFC 7519. https://www.rfc-editor.org/rfc/rfc7519

[21] Docker. Docker Compose. https://docs.docker.com/compose/

[22] Nginx. Beginner’s Guide. https://nginx.org/en/docs/beginners_guide.html

[23] Cobra, Viper và TOML. Tài liệu CLI và cấu hình. https://cobra.dev/docs/ và https://github.com/spf13/viper và https://toml.io/en/v1.0.0

[24] Prometheus. Overview. https://prometheus.io/docs/introduction/overview/

[25] The Go Authors. Diagnostics. https://go.dev/doc/diagnostics

[26] Francia, S. Go’s New Brand. The Go Blog, 2018. https://go.dev/blog/go-brand

[27] PostgreSQL Global Development Group. PostgreSQL 17 Press Kit. https://www.postgresql.org/about/press/presskit17/

---
[28] Daisy. Bản kiểm thử ngày 18/12/2026. Lược đồ 000006 trong was/migrations, hợp đồng was/api/openapi.yaml, ca discovery_test.go trong was/tests/integration và kết quả trình duyệt trong data/catalog/evidence.

# PHỤ LỤC

## A. Chuẩn bị và trình diễn

1. Chuẩn bị máy phát triển có Docker Compose. Đọc hướng dẫn bàn giao của kho dự án để tạo cấu hình local, chuẩn bị cơ sở dữ liệu và khởi động WAS, Viewer, worker, Redis, RabbitMQ và Prometheus.
2. Mở Viewer tại địa chỉ được cấu hình. Kiểm tra trạng thái kết nối, sau đó nạp catalog demo vào môi trường thử nghiệm theo hướng dẫn dữ liệu. Dùng tài khoản thử nghiệm riêng cho khách và quản trị viên.
3. Với vai trò khách, lọc danh mục, chọn sản phẩm, thêm vào giỏ, xác nhận địa chỉ và đặt COD. Với Admin, cập nhật đơn từ xác nhận đến giao. Quay lại tài khoản khách để đọc thông báo và thử gửi đánh giá.
4. Chạy smoke trên cơ sở dữ liệu thử nghiệm và xem kết quả nghiệp vụ. Chạy continuous trong lúc mở monitor để quan sát chỉ số thay đổi. Dừng trình giả lập sau demo và giữ báo cáo JSON ở môi trường thử nghiệm.

## B. Cách đọc minh chứng

Để kiểm tra phiên bản 6, đối chiếu Bảng 5.4 với tệp browser-results.json trong data/catalog/evidence và ca TestDiscovery trong was/tests/integration. Bảng 5.2 mô tả dữ liệu của bộ giả lập ngày 01/12. Bảng 5.3 trình bày số đo tải ngày 30/11. Mỗi bảng có phạm vi và đơn vị đo riêng.

## C. Liên kết bàn giao

Kho Daisy chứa mã nguồn, tài liệu vận hành, giấy phép ảnh và minh chứng kiểm thử. Dùng thư mục tài liệu kỹ thuật để xem cách cấu hình và câu lệnh tương ứng với revision đang chạy. https://github.com/Kroniirys/E-com
