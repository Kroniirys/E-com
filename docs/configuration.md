# CLI Cobra và cấu hình TOML

WAS dùng Cobra cho command/flag và Viper để nạp cấu hình. CLI chính là `was/bin/ecom`; các binary `api`, `worker`, `migrate`, `seed`, `healthcheck`, `events`, `importcatalog` là wrapper dùng cùng command tree, giữ cách gọi cũ. Không cần chuyển script test đang dùng binary cũ ngay lập tức.

## Bắt đầu

Từ thư mục gốc:

```sh
make build
was/bin/ecom --help
was/bin/ecom --version
cp was/configs/config.example.toml was/configs/config.toml
chmod 600 was/configs/config.toml
# Điền cấu hình local hoặc truyền DATABASE_URL, AUTH_JWT_SECRET, RABBITMQ_URL qua env.
was/bin/ecom --config was/configs/config.toml config check --profile api
was/bin/ecom --config was/configs/config.toml config check --profile worker
was/bin/ecom --config was/configs/config.toml migrate up
was/bin/ecom --config was/configs/config.toml seed
was/bin/ecom --config was/configs/config.toml api
# Terminal khác:
was/bin/ecom --config was/configs/config.toml worker
```

`config check` chỉ kiểm cấu hình, không kết nối DB/Redis/broker, không in URL/password/JWT. Kiểm tra readiness bằng `healthcheck` hoặc endpoint của dịch vụ sau khi chạy. TOML mẫu không có database URL, JWT hay broker credential hợp lệ: phải cung cấp trước khi chạy API/worker. Seed mẫu mặc định chỉ seed store (`demo_data=false`); bật demo có chủ đích và cấp đủ password nếu cần.

## Thứ tự ưu tiên

**Flag được truyền rõ → env không rỗng → TOML → mặc định trong mã nguồn.** Flag không truyền không che giá trị trong file; boolean `false`, số `0`, mảng rỗng vẫn được giữ. Env rỗng được coi là chưa cung cấp. Để xóa danh sách đã có, dùng mảng rỗng trong TOML và bỏ biến env tương ứng.

Chọn file bằng `--config <file.toml>`; nếu không truyền dùng `ECOM_CONFIG`; nếu cả hai rỗng tìm lần lượt `config.toml`, `configs/config.toml`, `was/configs/config.toml` tương đối với working directory, chỉ dùng file đầu tiên. Không tìm trong HOME hoặc tự đọc file mẫu trên host. Không tìm thấy file mặc định thì chạy env-only như trước; file được chỉ định mà thiếu/lỗi quyền/lỗi cú pháp phải thất bại. Chỉ hỗ trợ TOML cho config file; từ chối key lạ và kiểu dữ liệu sai.

`.env` **không được CLI tự đọc**. Makefile hiện có và Docker Compose vẫn nạp `.env`; chạy `go run` hoặc binary trực tiếp thì export env cần thiết hoặc sử dụng private TOML. Không có hot reload: sửa config rồi restart dịch vụ. Instance Viper riêng cho mỗi command tree, không sửa process env.

Flags cấu hình dùng chung: `--env`, `--http-addr`, `--worker-http-addr`, `--request-timeout`, `--shutdown-timeout`, `--db-timeout`, `--cache-enabled=false`, `--mock-payments-enabled=false`. Secret không có flag riêng để tránh xuất hiện trong lịch sử shell/process arguments. Giá trị timeout là chuỗi Go duration như `5s`; các kiểm tra hiện có về thời gian, TLS, trusted proxy, demo/mock và môi trường vẫn áp dụng.

## Mapping TOML ↔ env hiện có

| Key TOML | Env | Kiểu TOML |
| --- | --- | --- |
| `app.environment`, `app.version` | `APP_ENV`, `APP_VERSION` | string |
| `http.address` | `HTTP_ADDR` | string |
| `http.allowed_origins`, `http.trusted_proxies` | `ALLOWED_ORIGINS`, `TRUSTED_PROXIES` | array string; env dùng dấu phẩy |
| `http.request_timeout`, `http.shutdown_timeout` | `REQUEST_TIMEOUT`, `SHUTDOWN_TIMEOUT` | string |
| `database.url`, `database.timeout` | `DATABASE_URL`, `DB_TIMEOUT` | string |
| `auth.jwt_secret` | `AUTH_JWT_SECRET` | string |
| `redis.url`, `redis.rate_limit_prefix` | `REDIS_URL`, `RATE_LIMIT_PREFIX` | string |
| `cache.enabled`, `payments.mock_enabled` | `CACHE_ENABLED`, `MOCK_PAYMENTS_ENABLED` | bool |
| `broker.url`, `broker.prefix` | `RABBITMQ_URL`, `BROKER_PREFIX` | string |
| `worker.http_address`, `healthcheck.url` | `WORKER_HTTP_ADDR`, `HEALTHCHECK_URL` | string |
| `seed.store_name`, `seed.shipping_fee_vnd` | `SEED_STORE_NAME`, `SEED_SHIPPING_FEE_VND` | string, integer |
| `seed.demo_data`, `seed.phase04_data` | `SEED_DEMO_DATA`, `SEED_PHASE04_DATA` | bool |
| `seed.catalog_data` | `SEED_CATALOG_DATA` | bool, thêm 154 sản phẩm khi bật demo |
| `seed.catalog_image_base` | `SEED_CATALOG_IMAGE_BASE` | URL ảnh local, mặc định dùng cổng Viewer 5173 khi chạy Go hoặc FRONTEND_PORT khi dùng Compose |
| `seed.admin_email`, `seed.admin_password` | `SEED_ADMIN_EMAIL`, `SEED_ADMIN_PASSWORD` | string |
| `seed.customer_email`, `seed.customer_password` | `SEED_CUSTOMER_EMAIL`, `SEED_CUSTOMER_PASSWORD` | string |
| `test.database_url` | `TEST_DATABASE_URL` | string |

`ALLOW_TEST_RESET` vẫn chỉ nhận qua env. Helper `testscope` và `loadfixture` giữ nguyên env-only và guard riêng; chúng không dùng TOML. Các biến điều phối Compose như port host, subnet, user/password khởi tạo container PostgreSQL/RabbitMQ và `GIN_MODE` vẫn thuộc env/Compose, không tự chuyển sang runtime TOML.

## Các lệnh hỗ trợ

```sh
was/bin/ecom migrate version
was/bin/ecom events inspect notifications
was/bin/ecom events replay catalog
was/bin/ecom healthcheck
# Từ was/ để đường dẫn manifest mặc định đúng:
cd was
bin/ecom importcatalog --validate-only
bin/ecom importcatalog --database ecom_phase06_test --admin-email admin@example.test --image-base-url http://127.0.0.1:18126/catalog-demo
# Chỉ thêm --apply khi muốn ghi; mặc định vẫn chỉ đọc.
```

Import chỉ dùng `test.database_url` / `TEST_DATABASE_URL`, tuyệt đối không tự dùng `database.url`; guard `APP_ENV=test`, loopback IP, tên `_test` trùng `--database` vẫn giữ. `--apply` và `--validate-only` loại trừ nhau. Migration `down-one` vẫn cần env xác nhận và DB test. Không có lệnh in toàn bộ cấu hình chứa secret.

Có thể chạy `make cli ARGS='config check --profile api'` từ root; Makefile chuyển vào `was/` và nạp `.env` như trước.

## Docker

Image WAS chứa `/app/ecom`, các binary wrapper và `/app/config.toml` lấy từ mẫu không có secret. CMD mặc định là `/app/ecom api`; Compose vẫn gọi seed/migrate/worker/healthcheck bằng wrapper cũ và truyền env; các giá trị env ghi đè file. Native và Docker dùng cùng loader/validator.

Muốn dùng file riêng trong Compose, tạo override local với bind mount read-only đến `/app/config.toml` hoặc đặt `ECOM_CONFIG` trỏ tới file đã mount. File phải đọc được bởi UID 65532 trong container. Chỉ giữ thông số không nhạy cảm trong file mount nếu không cần credential ở đó; secret có thể tiếp tục lấy từ env. Nếu muốn TOML quyết định một key, bỏ env tương ứng khỏi override Compose; không dùng env rỗng để xóa giá trị TOML.

File `config.toml`, `was/configs/*.local.toml` được Git ignore; cả hai Docker build context loại `**/config.toml` và `**/*.local.toml`. Chỉ file mẫu được đóng gói. Không commit cấu hình thật; private TOML đặt ngoài repo cũng được hỗ trợ.

Nguồn tham khảo: [Viper: precedence và TOML](https://github.com/spf13/viper), [Cobra: command/flag](https://github.com/spf13/cobra). Kết quả kiểm chứng được ghi riêng tại `docs/evidence/cli-toml/`.

## Monitor và profiling

Các nhóm TOML `monitoring` và `profiling` đã được bổ sung, cùng flag `--pprof-enabled`. Xem [monitor thống nhất](monitoring.md) để cấu hình URL nội bộ, cổng pprof và cách đọc profile. Viewer hiển thị trực tiếp trạng thái/biểu đồ từ Prometheus qua WAS; không dùng dashboard bên ngoài.

## Cấu hình bộ giả lập

`ecom simulate prepare/run` dùng nhóm `[simulation]`, cùng thứ tự flag → env → TOML → mặc định. Chuẩn bị dữ liệu yêu cầu `APP_ENV=test`, `TEST_DATABASE_URL` và `--database` khớp DB loopback `_test`; run dùng target/credential trong fixture private. Xem [mapping, TOML mẫu và lệnh chạy](../tools/simulator/README.md).
