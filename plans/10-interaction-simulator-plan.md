# Bộ giả lập tương tác và dữ liệu monitor

Ngày 01/12/2026. Phục vụ đồ án cá nhân, không đổi nghiệp vụ/schema/API. Không ước lượng thời gian.

1. `was/internal/simulator/fixture.go`: fixture riêng, namespace SIM-UUID, admin/customer/address/product/coupon qua service hiện có trong transaction; guard chính xác DB `_test` loopback và file private 0600 không ghi đè.
2. `client.go`, `report.go`: API client có Origin, cookie/refresh, timeout, request pacing chung, tôn trọng rate limit, idempotency key; báo cáo có giới hạn bộ nhớ và không chứa credential/token/body nhạy cảm.
3. `scenarios.go`, `runner.go`: browse/cache, COD cancel + hoàn kho/idempotency, COD delivered/coupon/review moderation, mock Failure→retry→Success, RBAC/validation/out-of-stock và notification thật qua worker. Smoke hữu hạn, continuous có nhịp/cap đơn và dừng Ctrl+C; chỉ tác động dữ liệu fixture.
4. `was/internal/cli/simulate.go`, `root.go`, `config/source.go`, TOML mẫu: Cobra `simulate prepare/run`, config flag > env > TOML; target preflight phải nhận đúng sản phẩm fixture trước đăng nhập/ghi API. Helper benchmark/k6 giữ riêng cho đo tải, không thay thế giả lập chức năng.
5. `tools/simulator/README.md`, TOML mẫu, tài liệu progress/monitor: hướng dẫn chạy với Docker DB test, report và tác động dữ liệu. Không tự xóa/reset DB, không giả metrics hoặc can thiệp fault vào service đang chạy.
6. Kiểm unit/race/vet/build, fixture atomicity/guard, fake HTTP refresh/cancel/redaction, smoke và continuous API/worker/Prometheus thực, đối chiếu stock/ledger/notification/monitor rồi dọn stack test riêng, giữ volume. Không tự commit/push.

## Phân tích và lựa chọn

Tạo dữ liệu trực tiếp trong SQL không kiểm được auth, idempotency, cache invalidation, checkout, event hay notification. Vì vậy chỉ dùng DB khi chuẩn bị namespace fixture qua service; toàn bộ tương tác sau đó đi qua API thật. Dùng CLI Go hiện có giúp tái sử dụng config và kiểu dữ liệu, không cần thêm dịch vụ cho đồ án.

Tách smoke hữu hạn để nhận kết quả pass/fail với continuous để duy trì hoạt động. Pacing là khoảng cách chung giữa request của mọi actor; cap đơn giới hạn tăng dữ liệu nhưng không dừng browse. Report của runner chứa kết quả assertion; Prometheus/monitor tiếp tục đo trạng thái hệ thống, hai nguồn bổ sung cho nhau.

Không tạo API quản trị simulator hay nút chạy tải trong Viewer. Không mở rộng thành công cụ benchmark, thanh toán thật, chaos test hoặc trình tự động thao tác browser. Có thể thêm scenario sau theo cùng fixture/client/assertion nếu yêu cầu đồ án mở rộng.

## Kết quả triển khai — 01/12/2026

Đã hoàn thành các hạng mục 1–6. Smoke cuối: 10 lượt kịch bản, 131 request, 6 đơn, không lỗi ngoài dự kiến. Continuous: kiểm nhịp, cap rồi browse, dừng duration/Ctrl+C và khóa chống chạy trùng; monitor nhận số liệu thật. Go unit/race/vet, Docker build/CLI và hai integration đạt. DB cuối có 32 đơn thuộc fixture, kho khớp ledger, không outbox chờ hoặc phiên runner còn hoạt động.

[Hướng dẫn](../tools/simulator/README.md), [báo cáo/evidence và giới hạn](../docs/evidence/simulator/README.md). Stack kiểm thử riêng được dừng bằng `down`, giữ named volume và private fixture/env bên ngoài repo; không commit/push.
