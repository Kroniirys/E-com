# Bộ giả lập tương tác E-com

Chạy **nghiệp vụ thật qua API**, không chèn số liệu giả vào Prometheus. Công cụ dùng Go stdlib, Cobra/Viper hiện có; không thêm dịch vụ hoặc dependency mới. Các luồng tạo request, thay đổi kho, outbox/event và notification thật để vừa kiểm tính năng vừa giữ monitor có dữ liệu.

## Phạm vi các kịch bản

| Scenario | Luồng và assertion |
| --- | --- |
| `browse` | Tìm/list catalog theo namespace fixture, xem sản phẩm và review; tạo cache hit/miss và HTTP metrics |
| `cod_cancel` | Thêm giỏ, COD checkout; gửi lại cùng idempotency key phải cùng ID/tổng tiền và chỉ trừ kho một lần; hủy và kiểm kho hoàn lại; nhận/đọc notification |
| `cod_delivery` | Preview coupon giảm 1.000 VND, checkout khớp quote/tổng tiền; Admin Confirmed → Processing → Shipped → Delivered; payment Paid; review chỉ sau giao, ẩn/hiện review phải phản ánh ở public API |
| `mock_retry` | Mock checkout → attempt Failure vẫn Pending → attempt mới Success thành Paid/Confirmed → giao hàng; notification thật |
| `negative` | Guest vào admin 401, Customer 403, quantity=0 trả 400, SKU hết kho trả 409; kiểm cả error code đúng, không coi các phản hồi này là lỗi ngoài dự kiến |
| `mixed` | Smoke chạy mỗi scenario một lần cho từng buyer; continuous xen kẽ 50% browse với các luồng trên |

Worker/RabbitMQ phải chạy để kiểm notification. Mock payment phải bật cho scenario `mock_retry`/`mixed`. Không mô phỏng thanh toán tiền thật, gửi email thật hoặc cố ý làm service ngừng hoạt động. k6 tại `was/tests/load/benchmark.js` tiếp tục dùng riêng cho benchmark tải; simulator tập trung hành vi và assertion.

## Chạy nhanh với stack test riêng

Từ thư mục gốc E-com, máy có Go/Docker:

```sh
python3 scripts/setup-verification.py --env-file /tmp/ecom-simulator.env --port-offset 6
# Dùng file/project mới; không ghi đè env hoặc reset DB cũ.
docker compose --env-file /tmp/ecom-simulator.env -p ecom-simulator-demo up -d --build --wait
make build

python3 tools/simulator/demo.py prepare --env-file /tmp/ecom-simulator.env --fixture /tmp/ecom-demo.fixture.json
python3 tools/simulator/demo.py smoke --env-file /tmp/ecom-simulator.env --fixture /tmp/ecom-demo.fixture.json --pace 100ms

# Chạy cho đến Ctrl+C, tối đa 200 lượt tạo đơn; sau đó vẫn browse để duy trì HTTP/cache metrics.
python3 tools/simulator/demo.py continuous --env-file /tmp/ecom-simulator.env --fixture /tmp/ecom-demo.fixture.json --pace 500ms --max-orders 200
# Hoặc một phiên hữu hạn:
python3 tools/simulator/demo.py continuous --env-file /tmp/ecom-simulator.env --fixture /tmp/ecom-demo.fixture.json --duration 5m --pace 250ms
```

Nếu process chưa nhận Docker group, dùng `sg docker -c 'docker compose ...'`. Native CLI đã được build trước khi chạy wrapper. Với offset 6, Viewer tại `http://127.0.0.1:18156/#/admin/monitor`; đăng nhập bằng tài khoản seed trong private env trên. Chuỗi khởi tạo tạo credential riêng, không in chúng ra terminal. Các env test dùng chung base port; không chạy hai project khác nhau cùng offset.

Wrapper Python chỉ đọc private env theo định dạng dự án và `exec` Go CLI; không source shell, không tự khởi động/dừng service và không in URL DB/password. Exit code và Ctrl+C chuyển thẳng tới runner. URL thực của phiên run lấy từ fixture; muốn đổi target, tạo fixture mới.

## Cobra và TOML trực tiếp

```sh
# Sau khi đã export APP_ENV=test và TEST_DATABASE_URL trỏ DB test loopback.
was/bin/ecom --env test simulate prepare --database ecom_demo_test \
  --base-url http://127.0.0.1:8080 --origin http://localhost:8081 \
  --fixture /tmp/ecom-demo.fixture.json --users 2

was/bin/ecom --env test simulate run --fixture /tmp/ecom-demo.fixture.json \
  --mode smoke --scenario mixed --pace 100ms --duration 2m
was/bin/ecom --env test simulate run --fixture /tmp/ecom-demo.fixture.json \
  --mode continuous --duration 0s --pace 500ms --max-orders 200
```

[TOML mẫu](config.example.toml) có nhóm `[simulation]`; có thể dùng `--config` và secret DB qua env hoặc private TOML bên ngoài repo. Flag truyền rõ → env → TOML → mặc định. Env tương ứng:

| TOML | Env |
| --- | --- |
| `simulation.fixture` | `SIMULATOR_FIXTURE` |
| `simulation.base_url`, `simulation.origin` | `SIMULATOR_BASE_URL`, `SIMULATOR_ORIGIN` |
| `simulation.users` | `SIMULATOR_USERS` |
| `simulation.mode`, `simulation.scenario` | `SIMULATOR_MODE`, `SIMULATOR_SCENARIO` |
| `simulation.duration`, `simulation.pace` | `SIMULATOR_DURATION`, `SIMULATOR_PACE` |
| `simulation.max_orders`, `simulation.report` | `SIMULATOR_MAX_ORDERS`, `SIMULATOR_REPORT` |

`users`: 1–4 buyer (thêm một Admin riêng). `pace`: khoảng cách tối thiểu giữa các request, **dùng chung cho toàn phiên**, 10ms–10s; không phải sleep riêng cho mỗi user. `duration`: tối đa 24h, `0s` chỉ cho continuous. `max-orders`: 1–10.000, là cap số lượt đặt hàng bắt đầu, không cam kết mọi lượt đã commit. Smoke phải đủ cap để chạy hết scenario đã chọn. Sau cap, các luồng tạo đơn được đánh dấu skipped và thay bằng browse; không tự tăng cap. Các lượt logout cuối phiên không cần giữ nhịp tạo tải.

## Fixture và bảo vệ dữ liệu

- `prepare` yêu cầu `APP_ENV=test`, URL PostgreSQL loopback IP/cổng rõ, tên DB `_test` trùng chính xác `--database`; không dùng `DATABASE_URL` thay cho `TEST_DATABASE_URL`. Không tạo/migrate/reset DB tự động; cần migrate v5 và seed store trước.
- Tạo namespace `SIM-<UUID>`: một Admin, 1–4 Customer, địa chỉ test, mỗi buyer một SKU có stock 40, một SKU hết kho và một coupon. Dùng service catalog/inventory/coupon hiện có trong transaction, gồm ledger/outbox. Lỗi giữa chừng rollback toàn lượt.
- File fixture chứa credential của **các account test mới**, không lấy password của tài khoản seed/người dùng đang dùng. File 0600, không ghi đè file cũ; không commit hoặc chia sẻ. Mỗi fixture được runner chấp nhận trong 7 ngày. Nếu file không ghi được sau DB commit, các bản ghi test có thể vẫn còn; không tự xóa dữ liệu để che lỗi.
- Trước đăng nhập hoặc ghi API, runner đọc environment và đối chiếu toàn bộ ID/SKU ngẫu nhiên của fixture với target. API đích phải local và trả đúng marker; không cho gọi server từ xa hoặc môi trường `production`. Origin có thể dùng localhost để khớp CORS; không giả X-Forwarded-For để vượt limiter.
- Chỉ sửa cart, stock, order/review/notification của fixture; stock thấp được bổ sung qua API điều chỉnh kho với audit ledger. Bản ghi thật/ABO hiện có không bị sửa. Inventory API hiện phân trang; runner tìm đúng product ID, không dựa vào giả định `q` sẽ lọc tồn kho.
- Một fixture chỉ được chạy bởi một tiến trình; `.lock` chứa PID giúp ngăn hai runner tranh cùng cart. Sau SIGKILL có thể còn lock; chỉ xóa nó khi đã xác minh process cũ dừng. Không tự chiếm lock.
- Cookie refresh tự xoay khi access token hết hạn. Tôn trọng 429/Retry-After, không nới limiter; chạy lại nhiều phiên liên tiếp có thể phải đợi đăng nhập. Phiên do runner tạo được logout khi dừng, account và dữ liệu nghiệp vụ vẫn giữ để xem lại.
- Ctrl+C/SIGTERM dừng nhận request mới, hủy wait/network và ghi report. Có thể dừng giữa một chuỗi thao tác, để lại đơn Pending hoặc cart test; ghi `interrupted_cycles`, không giả định chuỗi API có transaction xuyên nhiều request. Không tự hủy/xóa đơn để làm đẹp kết quả.

## Báo cáo và monitor

Mặc định runner in nhịp thống kê và đường dẫn JSON private trong `/tmp`. Có thể truyền `--report /tmp/my-run.report.json`; file phải mới. Report cập nhật mỗi 10 giây sau xác thực và khi dừng, ghi atomic; có trạng thái preflight/auth từ đầu, ghi rõ lỗi nếu không bắt đầu được.

Có tổng HTTP/status, expected negative, rate-limit wait, scenario pass/fail/skip, cap đơn, chuỗi bị ngắt và tối đa 20 mẫu lỗi với stage/code/request ID. Latency mean dùng toàn phiên; p95 tính trên tối đa 2.000 request gần nhất, không phải benchmark đầy đủ. Không ghi body request/response, token, cookie, password hoặc DSN. Không tự đặt SLO hay coi HTTP 4xx có chủ đích là lỗi hệ thống.

Exit 0 khi các kiểm tra hoàn tất không có lỗi ngoài dự kiến; smoke dừng trước khi đủ scenario hoặc có lỗi trả exit 1. Continuous dừng theo duration/Ctrl+C có thể có chuỗi interrupted được ghi rõ. Report không thay thế việc đọc snapshot DB khi kiểm các invariant cuối cùng.

Monitor nhận HTTP/latency/cache, DB pool/outbox, worker event và notification từ hoạt động thật. Các counter retry/DLQ có thể vẫn là 0 nếu không có lỗi; không ghi giả chúng. Cần ít nhất hai scrape và traffic trải qua các scrape để tính rate. Toàn bộ nằm trong [monitor thống nhất](../../docs/monitoring.md).

[Xem kết quả kiểm chứng và giới hạn](../../docs/evidence/simulator/README.md). Không dọn volume hay dữ liệu ngoài scope; dừng stack test bằng Compose `down` thông thường nếu không cần chạy nữa.
