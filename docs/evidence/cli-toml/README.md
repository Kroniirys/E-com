# Kiểm chứng Cobra/Viper/TOML

Ngày 01/12/2026, phạm vi WAS của E-com. Không đổi schema v5/OpenAPI/nghiệp vụ và chưa tích hợp pprof/Grafana trong lượt này.

- `unit.txt`: toàn bộ `go test ./...` đạt, gồm test mới cho precedence, false/zero/mảng, instance isolation, file lỗi/type/key lạ, không lộ secret, config discovery, help/argument và validator TLS.
- `race.txt`: race detector cho `internal/config` và `internal/cli` đạt.
- `vet.txt`, `build.txt`: vet toàn bộ module đạt (file vet rỗng nghĩa là không có diagnostic), build CLI chung và 7 binary tương thích đạt.
- `native-smoke.json`: API và worker chạy với TOML private, bỏ các runtime env đang map. Migrate/seed lặp/version, healthcheck, inspect DLQ, catalog public và login bằng tài khoản seed đạt; app version đọc từ TOML, phí ship integer 0 giữ đúng. Kiểm reset/cleanup và boolean lỗi bị từ chối, import validate offline đạt. Process riêng đã dừng.
- `docker-build.txt`, `docker-start.txt`, `docker-smoke.json`: image mới build và API/worker ready. Mount TOML read-only không chứa secret có version `cli-docker-file`/HTTP port 9080, nhưng env Compose ghi đè thành `phase06`/8080 như mong đợi. Cả hai profile config check, wrapper healthcheck và migrate version đạt. Seed không ghi đè store/fee=0 đã tạo trong native smoke.
- Secret scan local theo pattern và giá trị secret của private env: không có finding; xem `secrets.json`. Không có bảo đảm phát hiện mọi loại secret ngoài phạm vi pattern.

Stack riêng `ecom-cli-config-test`, PostgreSQL 55486, API 18135, worker 18137; DB `ecom_phase06_test`. Private env/TOML nằm trong `/tmp`, không lưu vào repo/evidence. Chỉ TOML không có secret được mount Docker, đọc được bởi UID 65532. Không sử dụng/reset DB phát triển hoặc DB catalog demo cũ. Sau kiểm chứng dừng container/network test, giữ named volume và private file để kiểm lại.

Lượt test đầu trong sandbox thiếu quyền tải module đã được chạy lại qua cơ chế cấp quyền. Smoke native ban đầu dùng header version không thuộc contract API và thiếu Origin ở login; đã sửa kiểm thử sang `/api/v1/foundation` và Origin hợp lệ, không thay API hoặc nới CORS. Không tính các lượt đó là pass; JSON trên là lượt cuối đã đạt. Không chạy lại E2E giao diện hoặc toàn bộ integration nghiệp vụ vì phạm vi là startup/config/CLI; phần nghiệp vụ không thay đổi.

Tự review: trace tất cả runner và wrapper; không còn `os.Args`/`flag.Parse` trong runner nghiệp vụ, chỉ Cobra parse; toàn bộ runtime key cũ được map; guard import chỉ dùng test URL và acknowledgement reset vẫn env-only. CLI không dump cấu hình chứa secret, file lỗi được redaction, chưa bật hot reload. `testscope`/`loadfixture` được giữ nguyên.
