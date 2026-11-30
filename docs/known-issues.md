# Hạn chế và việc chưa kiểm chứng

## Docker đã kiểm chứng trong Phase 05

Yêu cầu tạm hoãn trước đây đã được thay bằng yêu cầu kiểm Docker cùng Phase05. Đã build/start thật trên project ecom-phase05-verify với volume/cổng riêng, kiểm Nginx/API/worker/Redis/RabbitMQ/Prometheus và failure/recovery/restart. Các log cũ giữ nguyên là lịch sử, không sửa thành kết quả Docker pass của thời điểm trước.

## Phạm vi còn lại

- Phase06 đã kiểm chứng Base local: hồi quy/security, benchmark50/100VU và backup/restore; xem testing-report và handover. Không có chứng nhận triển khai public hoặc cam kết SLO.
- Worker đã relay/consume/retry/DLQ; mock email chỉ console, không gửi email thật.
- Ảnh lưu metadata/URL HTTP(S), chưa upload hoặc backend-fetch. Trình duyệt cần truy cập được nguồn ảnh.
- Không có payment gateway tiền thật, refund, biến thể, nhiều kho/nhiều người bán hoặc triển khai public trong Base.

## Lưu ý vận hành hiện tại

- Native API không tin X-Forwarded-For mặc định. Nginx Compose đã có proxy /32 riêng và overwrite IP nguồn, kiểm chứng hai khách không bị gộp quota. Vite chỉ dành development; nếu thêm proxy ngoài Nginx cần cấu hình trust chain theo môi trường.
- Web Locks bảo vệ refresh nhiều tab trên trình duyệt hỗ trợ. Nếu thiếu Web Locks và xảy ra refresh replay, server vẫn revoke family; người dùng cần đăng nhập lại.
- Refresh cookie Secure ngoài development/test; cấu hình Origin và HTTPS phải khớp khi triển khai. Access token nằm trong memory, không lưu localStorage.
- `scripts/setup-local.py` tạo secret và demo password local, không ghi đè `.env`. Seed chỉ dành development/test, chạy lại không sửa tài khoản hoặc stock đã có. Không dùng tài khoản demo ở môi trường public.
- Cơ sở dữ liệu schema v5 bắt buộc trước app hiện tại. Rollback schema chỉ trên test có kiểm soát; dữ liệu cần giữ ưu tiên backup/migration sửa tiến.

Xem [tiến độ và bằng chứng](PROGRESS.md), [review Phase 03](review-phase-03.md).

## Giới hạn giao dịch Phase 03

- Mock chỉ là mô phỏng local/test, tối đa5attempts, không cổng thanh toán hoặc tiền thật. Production chỉ COD trong phạm vi đã triển khai; bật mock trong production làm startup thất bại.
- Không có refund; đơn Paid hoặc đã Shipped không được hủy. Nếu điều chỉnh tăng stock tới trần trước khi hoàn đơn, cần giảm stock hợp lệ trước khi hủy; server không bỏ qua trần quantity để hoàn.
- Outbox đã publish/consume trong Phase05, gồm product/category/admin adjustment. Log staged có thể thuộc transaction rollback; đối chiếu outbox/inbox thay vì coi log là bằng chứng commit.
- Intent recovery thuộc sessionStorage của tab và tài khoản. Đóng tab/xóa storage có thể mất nút khôi phục; lịch sử đơn vẫn là nguồn đối chiếu, idempotency server không bị xóa theo browser.

## Lưu ý Phase 05

Cache vẫn đọc DB generation để bảo đảm visibility; đã có benchmark local50/100VU, không phải cam kết capacity dài hạn. Khi restore DB/đổi dataset cần đổi namespace hoặc dọn cache có kiểm soát. Worker dùng at-least-once, notification DB chống trùng; console mock email có thể lặp, không hứa exactly-once ngoài DB. Retry transient tối đa3lần rồi DLQ; cần inspect/replay khi dependency phục hồi sau khi đã hết retry.

Docker hiện kiểm ở local development với HTTP/AMQP nội bộ. Chưa là chứng nhận triển khai public, trust reverse proxy/HTTPS và bảo mật môi trường thực vẫn cần kiểm theo Phase06. Không publish management/metrics ra Internet.

## Giới hạn quan sát trong Phase 06

Lượt tải cuối0HTTP outcome ngoài dự kiến nhưng relay xử lý chậm hơn tốc độ API tiếp nhận: outbox pending peak quan sát14553, drain sau tải khoảng64.20giây. Notification vì vậy có thể trễ đáng kể khi tải cao; không có SLO latency được giao. Cần đo/điều chỉnh relay/query/consumer theo tài nguyên và dataset triển khai trước khi hứa capacity. Không mất sự kiện hoặc nhân notification trong lượt kiểm này.

Benchmark dùng host chung, không quota container và dữ liệu test giữ từ lượt trước;300VU/chạy tải dài hạn chưa kiểm. Secret scan cục bộ theo pattern và giá trị env test, không có entropy/provider validation. Chưa scan CVE OS image hay pentest public; chi tiết tại [testing](testing-report.md), [benchmark](benchmark-report.md).
