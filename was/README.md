# WAS — Backend

Go module của backend E-commerce Base. Toàn bộ entrypoint, mã nguồn Go, SQL migration, integration tests và binary build nằm trong thư mục này.

```bash
make build
make test
make vet
make run
```

Make nạp `../.env`. Lệnh `go ...` trực tiếp cần environment tương ứng và chạy từ `was/`. Binary xuất ở `bin/`, không commit. Module path giữ `ecommerce.local/base` để không đổi import nghiệp vụ khi di chuyển thư mục.

Contract tại [api/openapi.yaml](api/openapi.yaml), embed vào API qua `api/embed.go`. Viewer chỉ đọc contract để sinh type. Không cần thư mục Markdown `docs/` để build backend.

Phase 02 có module auth/users/catalog/inventory và schema v2. API cần `AUTH_JWT_SECRET` cùng `REDIS_URL`; migrate/seed/worker chỉ đọc cấu hình theo vai trò. Tài khoản demo lấy từ `.env`, tạo bằng script setup tại root.

Integration test dùng `TEST_DATABASE_URL` có database tên `*_test` và `TEST_REDIS_URL`; xem [hướng dẫn workspace](../README.md). Dockerfile backend dùng build context chính thư mục `was/`; Docker đã được kiểm chứng trong Phase05/06; hướng dẫn và evidence tại workspace.

Phase 03 thêm cart/orders/payments, schema v3, money/idempotency/outbox. Cart/checkout và lifecycle dùng chung transaction/row lock; mock flag chỉ cho local/test. Outbox chưa publish. Xem [state machine](../docs/order-payment-state-machine.md) và [kiểm chứng](../docs/PROGRESS.md).

Phase05: schema5, cache/metrics, worker relay/consumer và cmd/events inspect/replay. Native worker cần RABBITMQ_URL/REDIS_URL/BROKER_PREFIX; API không cần broker để checkout. Xem [operations](../docs/operations.md).

CLI hiện tại dùng Cobra/Viper: `bin/ecom --help`, `bin/ecom --config configs/config.toml api`, `bin/ecom config check --profile api`. Các binary cũ dùng chung command tree để giữ tương thích. TOML mẫu tại `configs/config.example.toml`; [mapping env, precedence và Docker](../docs/configuration.md). `make cli ARGS='config check'` dùng env từ Makefile như trước.
