# Kiểm chứng monitor thống nhất

Ngày 01/12/2026. Yêu cầu chốt: chỉ có giao diện monitor của E-com; Grafana đã được loại khỏi Compose/config/source/frontend. Prometheus thu thập dữ liệu, WAS tổng hợp, Viewer tự vẽ biểu đồ. pprof là chẩn đoán tùy chọn trên listener riêng.

| Kiểm tra | Bằng chứng |
| --- | --- |
| Toàn bộ Go unit, race monitor/profiling/config/CLI/metrics, vet | `unit.txt`, `race.txt`, `vet.txt` và `collector-final.txt` |
| API monitor chỉ Admin, guest 401/customer 403, query tùy ý 400, pprof không trên API; contract 68 route | `integration.txt` |
| Viewer 23 unit, lint/typecheck/build; OpenAPI validate | `viewer-unit.txt`, `viewer-lint.txt`, `viewer-build.txt`, `contract.txt` |
| Build và startup Docker cuối không có dịch vụ Grafana | `docker-build.txt`, `docker-start.txt` |
| Snapshot thực: 6 dịch vụ, 14 metrics, lịch sử 61 điểm/15 phút, chỉ link pprof tùy chọn | `runtime-results.json`, `snapshot.json` |
| CPU/heap API và heap Worker đọc được bằng Go pprof | `pprof-cpu.txt`, `pprof-heap.txt`, `pprof-worker-heap.txt`; file binary giữ ở `/tmp`, không commit |
| Browser desktop/mobile 390px, login quay lại monitor; Prometheus stop hiện thiếu dữ liệu thay vì 0, khôi phục thành công | `browser-results.json`, `monitor-desktop.png`, `monitor-mobile.png`, `monitor-degraded.png` |
| Secret scan local theo pattern + giá trị env test | `secrets.json`; giới hạn scan ghi trong JSON |

Đã xem ảnh desktop và đối chiếu các giá trị với snapshot; metric thiếu mẫu không được đổi thành 0 hoặc nối đường qua khoảng trống. Không có iframe hay yêu cầu đăng nhập công cụ dashboard ngoài. Các số runtime chỉ là kết quả local, không phải chứng nhận năng lực tải hoặc SLO.

Môi trường riêng: project `ecom-monitor-test`, DB `ecom_phase06_test`, API 18145, Viewer 18146, worker 18147, Prometheus 19146, pprof API 19650/worker 19651. Private config `/tmp/ecom-monitor-test.env` nằm ngoài repo. Chỉ tạo tải GET sản phẩm và đăng nhập tài khoản seed; không reset DB phát triển/DB catalog demo khác. Sau kiểm chứng dừng container/network test, giữ dữ liệu volume. Container và volume Grafana prototype do lượt này tạo đã được dọn riêng theo yêu cầu bỏ Grafana.

Lượt kiểm đầu của frontend cần sửa mock API để giữ tham chiếu ổn định; đã kiểm lại 23 test đạt. Runtime check ban đầu chỉ tạo một burst trước baseline scrape nên mean/p95/error ratio chưa có mẫu hợp lệ; giữ nguyên hành vi no-data và chuyển bài kiểm sang tải trải qua nhiều lượt scrape. Đã sửa login-return cho route monitor mới và xác minh bằng Chrome. Không tính các lượt thử lỗi là pass.

Tự review: trace config TOML/env → Cobra runner → listener/collector → Admin middleware → OpenAPI/generated type → Viewer; metrics có label route template, không chứa user/order/token. PromQL cố định, không proxy URL do client chọn, provider response/timeout được giới hạn, snapshot cache ngắn; pprof không đăng ký vào HTTP router của ứng dụng. Tài liệu và plan cùng scope một giao diện. Không chạy lại toàn bộ E2E nghiệp vụ trong lượt này; giữ nguyên nghiệp vụ/schema v5.
