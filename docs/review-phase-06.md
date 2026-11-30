# Review Phase 06 — Kết quả và sửa lặp

Ngày 2026-11-30, phạm vi E-com độc lập. Reviewer độc lập rà proxy/config/wiring, công cụ fixture/backup/benchmark, guard dữ liệu, ma trận và hướng dẫn tái lập. Reviewer chính đối chiếu mã nguồn, toàn bộ raw results và các invariant; không tự approve artifact.

| ID / mức độ | Vấn đề xác nhận | Sửa và kiểm chứng |
| --- | --- | --- |
| BE-R01-01 / Medium | Nginx làm mọi khách chia cùng IP rate limit | Proxy /32 riêng + overwrite header, unit/router/config, integration login/refresh/direct spoof và haiIP Docker thật PASS |
| P06-RV-01 / Medium | URL restore dùng replace chuỗi có dấu ? nên URL khôngquery vẫn trỏ DB nguồn | Parse/rebuild path, regression có/khôngquery, backup/restore API trên DB mới PASS |
| P06-RV-02 / Medium | Guard POSTGRES_DB chưa đối chiếu DATABASE_URL, có thể tạo fixture vào DB test khác | Ràng buộc path/host/port/options; EXPECTED_LOAD_DATABASE +prefix/test flag; regression saiDB/host/port/schema PASS |
| P06-RV-03 / Medium | Hướng dẫn mới chưa cài host npm tools/browser/k6 trước chạy test | Bổ sung npm ci, Playwright install, Go helper và pull image theo thứ tự; reviewer đối chiếu command/runner |
| P06-RV-04 / Low | Báo cáo nói bound300s chung trong khi script chờ2điều kiện lần lượt | Ghi rõ300s mỗi điều kiện, tối đa600s; sốđo thực drain64.20s |

Tất cả finding trên đã xử lý. Không còn finding cụ thể cần sửa trong phạm vi đã rà. Hai hạn chế kiểm chứng được giữ công khai: k6 attempt01 timeout60s (không dùng làm lượt recovery đạt) và Dockerbrowser đầu phụ thuộc sản phẩm ở trang đầu (sửa test dùng search rồi kiểm lại). Không purge dữ liệu hoặc đổi kết quả lỗi thành pass. Raw, phạm vi và thống kê cuối ở [testing report](testing-report.md), [benchmark](benchmark-report.md).

Giới hạn: review không phải pentest public, OS-image CVE scan hay cam kết capacity dài hạn. Worker relay có backlog dưới tải, secret scan cục bộ có phạm vi pattern rõ; các giới hạn này được bàn giao thay vì ẩn trong kết luận.
