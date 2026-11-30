# Bàn giao E-commerce Base

Repository là nguồn mã chuẩn, gồm `was/` (Go), `viewer/` (React), migration, contract, Compose và scripts. Không có cây source thứ hai. Xem [nghiệm thu](acceptance-matrix.md), [kiểm thử](testing-report.md), [benchmark](benchmark-report.md), [vận hành](operations.md) và [hạn chế](known-issues.md).

## Khởi chạy local mới

Cần Docker Engine/Compose, Git. Native verification cần Go theo was/go.mod, Node theo viewer/package.json, Python3 và Chrome/Playwright. Trên Linux, process cần quyền nhóm docker; có thể dùng `sg docker -c 'docker compose ...'` nếu phiên hiện tại chưa nhận nhóm. Không đổi quyền socket.

```bash
python3 scripts/setup-local.py
docker compose up -d --build --wait
```

Script tạo `.env` riêng, không ghi đè cấu hình cũ hoặc hiển thị secret. Tài khoản demo lấy từ `SEED_ADMIN_EMAIL/PASSWORD` và `SEED_CUSTOMER_EMAIL/PASSWORD` trong `.env`; xem trên máy của mình, không đưa vào log/ticket/Git. Nếu đã có `.env` Phase04/05, giữ credential hiện tại; bổ sung các biến còn thiếu theo `.env.example`, không tạo secret mới cho volume RabbitMQ/PostgreSQL đang có. Proxy subnet/IP phải còn trống trên máy; nếu trùng, đổi cả VIEWER_PROXY_SUBNET và FRONTEND_PROXY_IP trước startup.

Viewer http://localhost:8081, API http://localhost:8080, worker http://localhost:8082, Prometheus http://localhost:9090, RabbitMQ management http://localhost:15672. Tất cả host port chỉ bind loopback. `/openapi.json`, `/api-docs/` trên Viewer và `/health/live`, `/health/ready` trên API có thể kiểm tại local. `/internal/metrics` không được proxy qua Viewer. Bản local dùng HTTP/AMQP nội bộ; chưa cấu hình phát hành Internet.

```bash
docker compose run --rm migrate up
docker compose run --rm seed
docker compose logs --tail=100 app worker
docker compose down
```

`down` giữ named volume. Không dùng `down -v`, prune hoặc reset để chữa lỗi dữ liệu. Seed lặp không thay password/stock/order đã có. Down migration chỉ dành DB test có guard; dữ liệu nghiệp vụ dùng sửa tiến. Các lệnh inspect/replay worker tại [operations](operations.md).

## Demo customer/admin

1. Customer đăng ký hoặc đăng nhập tài khoản demo, cập nhật hồ sơ và thêm địa chỉ.
2. Admin tạo category/product (SKU duy nhất, Active, ảnh URL), điều chỉnh stock với lý do; xem history. Không nhập trực tiếp trường stock trong product payload.
3. Customer tìm/lọc/sort sản phẩm, thêm cart, chọn địa chỉ và COD, xác nhận quote rồi checkout. Reload order và notification; đánh dấu đọc.
4. Admin chuyển Confirmed → Processing → Shipped → Delivered. COD thanh toán khi Delivered. Customer tạo review; admin ẩn/hiện với lý do. Dashboard xem khoảng ngày/timezone đúng order vừa tạo.
5. Admin tạo coupon percentage/fixed còn hạn và còn lượt; customer validate rồi checkout, kiểm tổng giảm. Coupon không hoàn lượt khi hủy.
6. Development/test có mock payment: chọn Mock, tạo attempt, mô phỏng Failed rồi retry Paid. Đơn Paid không hủy; COD Pending/Confirmed có thể hủy và hoàn stock đúng một lần. Mock bị cấm trong production và có thể tắt bằng config.

## Tái lập bộ kiểm chứng cô lập

Không chạy verification lên DB/queue vận hành. Chọn project mới và env mới ngoài repo. Các lệnh dưới đây dùng Linux/nhóm docker và các cổng mặc định riêng; nếu trùng, dùng `--port-offset` lúc setup.

```bash
python3 scripts/setup-verification.py --env-file /tmp/ecom-phase06.env
docker compose --env-file /tmp/ecom-phase06.env -p ecom-phase06-verify up -d --build --wait
export GO=/snap/go/current/bin/go
npm --prefix viewer ci
npm --prefix viewer exec -- playwright install chromium
make GO="$GO" build test-helper
python3 scripts/verify-phase06.py --env-file /tmp/ecom-phase06.env --action regression
python3 scripts/verify-phase05-docker.py --env-file /tmp/ecom-phase06.env --project ecom-phase06-verify --evidence docs/evidence/phase-06
docker pull grafana/k6
python3 scripts/verify-phase06.py --env-file /tmp/ecom-phase06.env --action benchmark
python3 scripts/verify-phase06.py --env-file /tmp/ecom-phase06.env --action browser
python3 scripts/verify-phase06.py --env-file /tmp/ecom-phase06.env --action docker
docker compose --env-file /tmp/ecom-phase06.env -p ecom-phase06-verify down
```

Chạy lần lượt: fault/backup cố ý dừng dependency, không chạy đồng thời với hồi quy/benchmark. Runner cần `GO` trỏ Go binary nếu máy không có vị trí mặc định; Chrome được tự tìm hoặc đặt PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH. Nếu không có Chrome, cài browser Playwright theo phiên bản đã khóa. Có thể dùng `make viewer-check`, `go test -race ./...`, `go vet ./...` trong `was/` và `python3 -m unittest discover -s scripts -p test_verification_scope.py -v` riêng.

Benchmark cần image k6 chính thức: `docker pull grafana/k6`; runner ghi digest thực vào evidence và dùng chính digest đó cho các lượt. Muốn tái lập đúng image đã đo, pull/tag digest trong `evidence/phase-06/k6-image.txt` thành grafana/k6:latest ở môi trường test riêng trước khi chạy. Dataset load là100customer,10product mới với stock100000/product; token/credential fixture chỉ lưu file0600 ở /tmp, không phải dữ liệu bàn giao. Seed/load runner không xóa dữ liệu; nên chọn project/volume mới khi muốn dataset giống lượt đo đầu.

Backup/restore chỉ tạo DB đích random có prefix Phase06, so count/content hash tất cả bảng, chạy API trên DB phục hồi rồi drop đúng DB đích. File dump có dữ liệu xác thực, giữ0600 trong /tmp, không commit. Không dùng file dump test này làm backup nghiệp vụ. Runbook phục hồi thật cần dừng writers, backup DB, restore sang DB mới, kiểm migration/seed/schema, đổi namespace/cache có kiểm soát và đối chiếu invariant trước mở traffic.

## Phạm vi kết luận

Base được kiểm ở môi trường development cô lập. Không cam kết SLO/capacity từ một lượt đo local ngắn. Production cần HTTPS, TLS dependencies, credential/quyền tối thiểu, proxy chain đúng môi trường, backup/retention/monitoring theo nhu cầu triển khai. Không bật trust-all proxy hoặc expose metrics/management để vượt kiểm tra.
