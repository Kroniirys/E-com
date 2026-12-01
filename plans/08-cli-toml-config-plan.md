# Cobra CLI và cấu hình TOML cho WAS

Yêu cầu ngày 01/12/2026: tích hợp Viper/Cobra trước khi mở rộng monitoring. Phạm vi E-com độc lập phục vụ đồ án; không áp gate artifact approved của TeemStone và không thay đổi nghiệp vụ/API/schema. Không có ước lượng thời gian.

1. `was/internal/config/source.go`, `source_test.go`, `was/configs/config.example.toml`: nạp TOML bằng Viper theo flag > env > file > mặc định; map env cũ vào key phân nhóm, từ chối file lỗi/key lạ/type sai, không in secret; kiểm thử precedence, mảng, false/0, lỗi file và isolation.
2. `was/internal/cli/`, `was/cmd/ecom/main.go`: Cobra root cùng api/worker/migrate/seed/events/healthcheck/importcatalog/config check. Chuyển startup hiện có vào runner dùng chung; flags không chứa secret; guard reset/import/replay được giữ.
3. `was/cmd/{api,worker,migrate,seed,events,healthcheck,importcatalog}/main.go`: wrapper dùng cùng command tree, giữ cách gọi cũ. Helper testscope/loadfixture tiếp tục chỉ dùng env và guard riêng.
4. `was/Makefile`, `was/Dockerfile`, `.gitignore`: build CLI mới, đóng gói TOML mẫu; cấu hình cá nhân không đưa vào Git. Env Docker cũ ghi đè TOML; không cần hot reload.
5. `docs/configuration.md`, `README.md`, `docs/PROGRESS.md`: hướng dẫn native/Docker, file config và mapping env; kiểm unit/race/vet/build/help/config check/import validate và smoke stack Docker thật với file TOML.

Khi lỗi: fail startup trước kết nối nếu config không hợp lệ; không tạo/reset DB tự động; không thay file config người dùng. Rollback bằng cách quay lại snapshot trước thay đổi; schema và dữ liệu không đổi. Không tự commit/push.

## Implementation Result

### Lần 1 (2026-12-01)

Hoàn thành bước 1–5. Cobra v1.10.2/Viper v1.21.0 được khóa trong Go module; startup chuyển sang runner chung, binary cũ là wrapper. Đã kiểm toàn bộ Go unit/vet/build, race cấu hình/CLI, native API/worker với TOML và Docker với file mount cùng env override. Guard reset/import và secret redaction được giữ. [Hướng dẫn](../docs/configuration.md), [evidence và giới hạn](../docs/evidence/cli-toml/README.md). Không tự approve, commit/push hoặc mở rộng monitoring trong lượt này.
