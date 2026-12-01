# Kiểm chứng bộ giả lập tương tác

Ngày 01/12/2026. Stack Docker riêng `ecom-simulator-test`, DB `ecom_phase06_test`; chỉ namespace fixture ngẫu nhiên. Không dùng dữ liệu người dùng thật, không reset DB hoặc xóa named volume. [Cách chạy](../../../tools/simulator/README.md), [plan và phân tích](../../../plans/10-interaction-simulator-plan.md).

## Kết quả

| Kiểm tra | Kết quả / evidence |
| --- | --- |
| Smoke cuối, 2 buyer | [131 request, 6 đơn, 10 scenario pass, 0 lỗi ngoài dự kiến](smoke-report.json); [log](smoke-verified.txt) |
| Continuous 70 giây | [697 request, cap 10 đơn, tiếp tục browse, 0 lỗi ngoài dự kiến](continuous-report.json) |
| Continuous cuối 30 giây | [300 request, cap 4 đơn, 0 lỗi ngoài dự kiến](continuous-final-report.json); 2 chuỗi browse bị ngắt do hết duration, ghi rõ trong report |
| Ctrl+C và khóa fixture | [Report dừng interrupted](interrupt-report.json), [log](interrupt.txt); runner thứ hai bị từ chối, khóa được gỡ khi runner đầu dừng |
| Go unit / race / vet | [Unit toàn module](unit.txt), [race simulator/CLI/config](unit-race.txt), [vet](vet.txt) đạt |
| PostgreSQL/Redis integration | [Hai test đạt](integration.txt): fixture lỗi giữa chừng rollback users/products/outbox; JWT có chữ ký hợp lệ nhưng đã hết hạn được refresh bằng cookie thật |
| Docker | [Build stack](docker-build.txt), [khởi động](docker-start-final.txt), [build CLI cuối](docker-build-cli-final.txt), [command help trong image](docker-cli.txt) đạt |
| Monitor | [Snapshot API](monitor-during.json), [ảnh Chrome](monitor-with-simulation.png): 6 service hoạt động, biểu đồ HTTP/latency/cache thật; retry/DLQ bằng 0 khi không có lỗi |
| Dữ liệu sau mọi lượt | [32 đơn: 20 Delivered/Paid, 12 Cancelled; 144 notification, 32 đã đọc, 2 review](database-invariants.json). Không stock âm/lệch ledger, item ngoài namespace, phiên runner hoặc outbox đơn chờ |
| Credential | [Đối chiếu password fixture với file Git](fixture-secret-scan.json) không finding; scan pattern/history và private env test cũng không finding |

Report chỉ chứa count/status/latency/ID và mẫu stage/code/request ID có giới hạn. Không đưa private fixture/password/token/cookie/DSN vào evidence. p95 của runner dùng tối đa 2.000 request gần nhất; kết quả này là kiểm tính năng và demo, không phải cam kết hiệu năng.

## Các lượt lỗi đã xử lý

- Lần khởi động đầu thiếu image frontend cho tên project mới: giữ [log lỗi](docker-start.txt); build app/frontend rồi khởi động thành công.
- [Smoke đầu](smoke-attempt-01.json) phát hiện giả định sai của simulator rằng inventory API lọc theo `q`. Chưa tạo đơn; sửa runner tìm exact product ID qua phân trang, các lượt sau đạt. Không thay API ngoài phạm vi.
- [Integration đầu](integration-attempt-01.txt) dùng Redis URL mặc định thay vì port offset của stack. Chạy lại với đúng cổng 56446, cả hai test đạt.
- Unit HTTP server không mở được listener trong sandbox hạn chế mạng; chạy lại với quyền listener local, unit/race đạt. Không sửa test để bỏ qua lỗi.

## Giới hạn và dọn dẹp

Mỗi fixture chỉ chạy một process, có 1–4 buyer và Admin riêng; fixture có hiệu lực 7 ngày. Có cookie refresh và backoff 429; không thay limiter. Chỉ mô phỏng COD/mock, không thao tác thanh toán/email bên ngoài. Ctrl+C hoặc deadline có thể để lại một chuỗi nghiệp vụ chưa hoàn tất; report ghi interrupted, không tự sửa DB để che lỗi. Lượt kiểm cuối không còn đơn dở dang.

Không cố ý làm DB/broker/worker ngừng hoạt động hoặc bơm retry/DLQ giả. Không kiểm browser shopping flow bằng simulator; Chrome ở đây kiểm monitor nhận hoạt động API thật. Benchmark và E2E hiện có giữ phạm vi riêng.

Đã dừng container/network của riêng stack test bằng Compose `down` ([log](cleanup.txt)), giữ named volume, private env/config/fixture ngoài repo để có thể khởi động và chạy lại. Các account/dữ liệu fixture vẫn ở DB test. Chưa commit/push.
