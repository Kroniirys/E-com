# Monitor tổng hợp cho đồ án

Ngày 01/12/2026. Tiếp nối Cobra/Viper/TOML đang triển khai, giữ nguyên thay đổi chưa commit. Không ước lượng thời gian, không đổi schema hay mở rộng sang hệ thống vận hành phức tạp.

1. `was/internal/config/monitoring.go`, `source.go`, `configs/config.example.toml`: cấu hình pprof và các địa chỉ monitor nội bộ/public; validator URL, địa chỉ bind và boolean.
2. `was/internal/profiling/`, `internal/cli/api.go`, `worker.go`: listener pprof riêng, mặc định tắt, profile CPU/heap/goroutine và timeout hữu hạn; đóng listener theo lifecycle. Không gắn debug vào API/Viewer.
3. `was/internal/platform/metrics/metrics.go`, `internal/worker/worker.go`: runtime heap/goroutine, histogram latency, DB pool/outbox và broker connectivity; giữ tên counter hiện có.
4. `was/internal/monitoring/`, `httpapi/`, OpenAPI: endpoint GET `/api/v1/admin/monitor`, quyền Admin, query cố định tới Prometheus, snapshot cache ngắn, history 15 phút, timeout và partial/no-data rõ ràng. PostgreSQL/Redis check trực tiếp; RabbitMQ quan sát từ worker, không tuyên bố là probe trực tiếp.
5. Compose/setup: chỉ Prometheus lưu dữ liệu, Viewer là giao diện monitor thống nhất. Không có dịch vụ/tài khoản/dashboard Grafana; ports host loopback, pprof mặc định tắt.
6. `viewer/src/pages/MonitorPage.tsx`, AdminPage, styles và test: trạng thái dịch vụ, metric/chart nhỏ, polling không chồng, giữ dữ liệu cũ có cảnh báo, hướng dẫn chẩn đoán Go tùy chọn, hướng dẫn pprof. Không cho FE gửi PromQL/URL tùy ý.
7. Unit/race/vet/contract/build; integration quyền và pprof boundary; Docker thực tế với Prometheus, profile Go đọc được, browser desktop/mobile và degraded khi Prometheus dừng. Dọn riêng stack test, giữ volume. Tài liệu/evidence riêng; không tự commit/push.

Yêu cầu chốt: loại bỏ hoàn toàn Grafana khỏi tích hợp; trạng thái và biểu đồ chỉ hiển thị trên Admin Monitor, không chuyển sang dashboard bên ngoài.

## Implementation Result

### Lần 1 (2026-12-01)

Hoàn thành bước 1–7 với phạm vi đã chốt bỏ Grafana. API Admin monitor tổng hợp 6 trạng thái và 14 metrics từ Prometheus; Viewer tự hiển thị 13 metric card/chart và trạng thái RabbitMQ qua metric của Worker. Có history 15 phút, null/gap, polling/refresh/stale state, login-return và chẩn đoán pprof tùy chọn. Docker chỉ cần Prometheus cho dữ liệu monitor; không có tài khoản/dashboard ngoài.

Đạt Go unit/race/vet, Viewer 23 unit/lint/typecheck/build/contract, integration quyền/route contract68, Docker/Chrome desktop/mobile và Prometheus outage/recovery. CPU/heap profile đọc được bằng Go tool. [Hướng dẫn](../docs/monitoring.md), [bằng chứng/giới hạn](../docs/evidence/monitoring/README.md). Giữ nguyên thay đổi Cobra/TOML chưa commit; không tự approve, commit/push.
