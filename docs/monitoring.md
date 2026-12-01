# Monitor thống nhất của E-com

Toàn bộ trạng thái và biểu đồ nằm tại **`/#/admin/monitor`** trong Viewer. Đăng nhập tài khoản Admin của E-com; không cần tài khoản dashboard riêng. Không tích hợp Grafana.

Luồng dữ liệu: API/worker xuất metrics → Prometheus thu thập và lưu lịch sử → WAS truy vấn cố định → trang Admin tự hiển thị số liệu và biểu đồ. Trình duyệt không gọi Prometheus trực tiếp và không gửi PromQL/URL tùy ý.

## Chạy Docker

```sh
# Cấu hình .env hiện có vẫn dùng được; các biến monitor mới có mặc định.
# Máy mới: python3 scripts/setup-local.py
# Nếu process hiện tại chưa nhận Docker group, bọc lệnh bằng sg docker -c '...'.
docker compose up -d --build
```

- Viewer: `http://localhost:8081/#/admin/monitor`.
- Backend đọc Prometheus qua `http://prometheus:9090` và worker readiness qua `http://worker:8082/health/ready` trong Docker network.
- Prometheus lưu dữ liệu vào named volume `prometheus-data`, retention 3 ngày, scrape mỗi 5 giây. Có thể tiếp tục kiểm tra kỹ thuật qua cổng local 9090, nhưng không cần mở nó khi dùng trang monitor.
- Các host port chỉ bind loopback. Không proxy `/internal/` hoặc `/debug/` qua Viewer.

Nếu chạy API/worker native, cấu hình URL Prometheus/worker trong TOML. Target trong `monitoring/prometheus.yml` hiện dành cho tên dịch vụ Docker; nếu Prometheus chạy native thì đổi target về địa chỉ API/worker thực tế và giữ tên job `api`/`worker`. Không coi việc backend chạy được là Prometheus đã có sample.

## Nội dung hiển thị

| Nhóm | Nguồn và ý nghĩa |
| --- | --- |
| API | Request đang trả snapshot; không phải probe từ máy bên ngoài |
| PostgreSQL, Redis | Kiểm readiness/PING trực tiếp có timeout |
| Worker | Readiness endpoint có kiểm broker, DB và Redis |
| RabbitMQ | Quan sát kết nối AMQP của Worker qua metric, không phải probe broker độc lập |
| Prometheus | Readiness endpoint của dịch vụ thu thập |
| HTTP | Request/giây, mean và p95 latency, tỷ lệ lỗi 5xx; loại health, scrape và endpoint monitor khỏi lưu lượng API được tính |
| Cache | Tỷ lệ hit trên hit + miss + fallback |
| DB/outbox | Connection pool của API đang mở/đang dùng, event chưa publish và tuổi event lâu nhất |
| Go runtime | Heap và goroutine của API |
| Worker events | Lượt retry và chuyển DLQ từ lần process khởi động; không phải số message hiện nằm trong queue |

Lịch sử 15 phút, bước 15 giây; tốc độ/tỷ lệ sử dụng `rate(...[5m])`. p95 được ước tính từ histogram bucket, không phải percentile đo riêng từng request. Snapshot cache 5 giây, toàn lượt thu thập giới hạn 2 giây, từng HTTP provider giới hạn 1,5 giây và payload hữu hạn. Trang làm mới mỗi 15 giây khi đang hiển thị, không tạo các lượt polling chồng nhau.

**Thiếu mẫu không phải số 0:** metric không có dữ liệu/NaN trả `null`, hiển thị dấu —. Biểu đồ giữ đúng cửa sổ thời gian và ngắt đoạn tại phần thiếu mẫu. Cần có ít nhất hai lượt scrape và lưu lượng trải qua các lượt đó để tính rate; một burst trước lần scrape đầu chưa đủ baseline. Khi provider lỗi, trang báo thiếu metrics; lỗi HTTP refresh thì giữ dữ liệu cũ có nhãn thời gian/cảnh báo. Đã xác minh Prometheus stop/recovery thật.

API monitor sử dụng cơ chế xác thực hiện có, vốn cần DB/Redis. Nếu các dependency xác thực ngừng hoạt động hoàn toàn, yêu cầu monitor cũng có thể thất bại; Viewer giữ dữ liệu cũ và báo lỗi, không tuyên bố snapshot cũ là dữ liệu mới. Các công cụ chẩn đoán local vẫn dùng độc lập khi cần.

## pprof cho API và worker

Mặc định tắt. Với Docker, đặt `PPROF_ENABLED=true` trong private `.env`, rồi recreate API/worker:

```sh
docker compose up -d app worker
curl --fail 'http://127.0.0.1:6060/debug/pprof/profile?seconds=10' -o /tmp/ecom-cpu.pprof
curl --fail 'http://127.0.0.1:6060/debug/pprof/heap' -o /tmp/ecom-heap.pprof
# Worker dùng cổng host 6061.
go tool pprof -top /tmp/ecom-cpu.pprof
go tool pprof -http=127.0.0.1:8085 /tmp/ecom-heap.pprof
```

pprof là chẩn đoán sâu khi cần, không phải giao diện monitor thứ hai. Hướng dẫn/liên kết nằm trong mục thu gọn **Chẩn đoán Go (tùy chọn)** ngay trên trang monitor. Không có dashboard ngoài nào bắt buộc để xem trạng thái hoặc biểu đồ của dự án.

Native hỗ trợ `ecom --pprof-enabled api` / `ecom --pprof-enabled worker`, hoặc TOML:

```toml
[profiling]
enabled = false
api_address = "127.0.0.1:6060"
worker_address = "127.0.0.1:6061"

[monitoring]
enabled = true
prometheus_url = "http://127.0.0.1:9090"
worker_url = "http://127.0.0.1:8082/health/ready"
api_pprof_url = "http://127.0.0.1:6060/debug/pprof/"
worker_pprof_url = "http://127.0.0.1:6061/debug/pprof/"
```

Env tương ứng: `PPROF_ENABLED`, `API_PPROF_ADDR`, `WORKER_PPROF_ADDR`, `MONITORING_ENABLED`, `MONITORING_PROMETHEUS_URL`, `MONITORING_WORKER_URL`, `MONITORING_API_PPROF_URL`, `MONITORING_WORKER_PPROF_URL`. `API_PPROF_PORT`/`WORKER_PPROF_PORT` chỉ điều phối port host Compose. Env/flag vẫn ghi đè TOML như phần [cấu hình CLI](configuration.md).

Native bind loopback; wildcard chỉ cho development/test để listener chạy bên trong container, host vẫn bind 127.0.0.1. Profile CPU mặc định 10 giây/tối đa 30, trace mặc định 1 giây/tối đa 5; server riêng có timeout. Có CPU/heap/allocs/goroutine/mutex/block/threadcreate, không bật lấy mẫu block/mutex liên tục. Chỉ GET được chấp nhận; listener lỗi bind làm startup thất bại, shutdown đóng listener. Không lưu profile vào Git; các lượt kiểm thử dùng file trong `/tmp`.

## Kiểm chứng lại

Dùng Compose project test riêng, không chạy fault trên stack chứa dữ liệu cần giữ:

```sh
python3 scripts/setup-verification.py --env-file /tmp/ecom-monitor-test.env --port-offset 5
# Nếu muốn kiểm pprof, bật PPROF_ENABLED=true trong private file trên.
docker compose --env-file /tmp/ecom-monitor-test.env -p ecom-monitor-test up -d --build --wait
node scripts/verify-monitoring.mjs --env-file /tmp/ecom-monitor-test.env --project ecom-monitor-test
```

Script browser bắt buộc project prefix `ecom-monitor-test` và DB `_test`; kiểm Admin, login-return, desktop/mobile, dừng/khôi phục riêng Prometheus và xác nhận chỉ có giao diện monitor của dự án. Có finally khôi phục Prometheus nếu test thất bại. Phải cài dependencies Viewer và Chrome; `CHROME_PATH` đổi đường dẫn Chrome nếu cần.

Xem [bằng chứng kiểm thử](evidence/monitoring/README.md), [Prometheus HTTP API](https://prometheus.io/docs/prometheus/latest/querying/api/) và [Go pprof](https://pkg.go.dev/net/http/pprof).

## Duy trì dữ liệu khi demo

Dùng [bộ giả lập tương tác](../tools/simulator/README.md) trên stack test riêng. Chạy `prepare` một lần rồi `smoke` để kiểm luồng; `continuous` tiếp tục browse/mua hàng theo nhịp cấu hình đến Ctrl+C. Sau cap đơn, runner tiếp tục browse. HTTP/cache/DB/outbox/notification là hoạt động thật; không bơm metrics giả hoặc cố ý tạo retry/DLQ. Giữ Worker/RabbitMQ và Prometheus chạy cùng API; cần ít nhất hai lần scrape để thấy rate. [Kết quả và ảnh monitor](evidence/simulator/README.md).
