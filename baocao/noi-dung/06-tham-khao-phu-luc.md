# TÀI LIỆU THAM KHẢO

[1] Daisy. Kho mã dự án, revision 7e0edc6. Manifest backend và frontend, migration, hợp đồng OpenAPI và cấu hình Docker. https://github.com/Kroniirys/E-com/tree/7e0edc6

[2] Daisy. Kiến trúc, mô hình dữ liệu, yêu cầu, vòng đời đơn và hợp đồng sự kiện. Thư mục docs của kho dự án, các tài liệu architecture, erd, requirements, order-payment-state-machine và events.

[3] Daisy. Cấu hình CLI và TOML, hướng dẫn chạy và bàn giao. Tài liệu configuration và handover trong thư mục docs của kho dự án.

[4] Daisy. Báo cáo kiểm thử tổng hợp và ma trận nghiệm thu Phase 06, ngày 30/11/2026. Tài liệu testing-report, acceptance-matrix và bộ minh chứng phase-06 trong kho dự án.

[5] Daisy. Tài liệu monitor thống nhất và minh chứng kiểm sự cố nguồn dữ liệu/thao tác trình duyệt. Tài liệu monitoring và bộ minh chứng monitoring trong kho dự án.

[6] Daisy. Báo cáo smoke, continuous và đối chiếu cơ sở dữ liệu của bộ giả lập, ngày 01/12/2026. Bộ minh chứng simulator và hướng dẫn trong kho dự án.

[7] Amazon.com. Amazon Berkeley Objects (ABO), bộ ảnh và siêu dữ liệu. Bản ghi công, giấy phép và nguồn gốc của tập con được lưu tại data/catalog trong kho Daisy. https://amazon-berkeley-objects.s3.amazonaws.com/index.html

[8] Daisy. Báo cáo và dữ liệu k6 Phase 06, ngày 30/11/2026. Tài liệu benchmark-report và bộ minh chứng phase-06 trong kho dự án.

---
## Tài liệu chính thức về công nghệ

[9] OpenAPI Initiative. OpenAPI Specification. https://spec.openapis.org/oas/v3.0.3

[10] The Go Authors. Documentation. https://go.dev/doc/

[11] Gin. Documentation. https://gin-gonic.com/en/docs/

[12] GORM. Transactions. https://gorm.io/docs/transactions.html

[13] React. Quick Start. https://react.dev/learn

[14] Microsoft. The TypeScript Handbook. https://www.typescriptlang.org/docs/handbook/intro.html

[15] Vite. Getting Started. https://vite.dev/guide/

[16] Tailwind CSS. Styling with utility classes. https://tailwindcss.com/docs/styling-with-utility-classes

[17] PostgreSQL Global Development Group. PostgreSQL 17, Transactions. https://www.postgresql.org/docs/17/tutorial-transactions.html

[18] Redis. Redis cache-aside. https://redis.io/docs/latest/develop/use-cases/cache-aside/

[19] RabbitMQ. Consumer Acknowledgements and Publisher Confirms. https://www.rabbitmq.com/docs/confirms

[20] Jones, M., Bradley, J. và Sakimura, N. JSON Web Token, RFC 7519. https://www.rfc-editor.org/rfc/rfc7519

[21] Docker. Docker Compose. https://docs.docker.com/compose/

[22] Nginx. Beginner’s Guide. https://nginx.org/en/docs/beginners_guide.html

[23] Cobra, Viper và TOML. Tài liệu CLI và cấu hình. https://cobra.dev/docs/ và https://github.com/spf13/viper và https://toml.io/en/v1.0.0

[24] Prometheus. Overview. https://prometheus.io/docs/introduction/overview/

[25] The Go Authors. Diagnostics. https://go.dev/doc/diagnostics

[26] Francia, S. Go’s New Brand. The Go Blog, 2018. https://go.dev/blog/go-brand

[27] PostgreSQL Global Development Group. PostgreSQL 17 Press Kit. https://www.postgresql.org/about/press/presskit17/

---
[28] Daisy. Bản kiểm thử ngày 18/12/2026. Lược đồ 000006 trong was/migrations, hợp đồng was/api/openapi.yaml, ca discovery_test.go trong was/tests/integration và kết quả trình duyệt trong data/catalog/evidence.

# PHỤ LỤC

## A. Chuẩn bị và trình diễn

1. Chuẩn bị máy phát triển có Docker Compose. Đọc hướng dẫn bàn giao của kho dự án để tạo cấu hình local, chuẩn bị cơ sở dữ liệu và khởi động WAS, Viewer, worker, Redis, RabbitMQ và Prometheus.
2. Mở Viewer tại địa chỉ được cấu hình. Kiểm tra trạng thái kết nối, sau đó nạp catalog demo vào môi trường thử nghiệm theo hướng dẫn dữ liệu. Dùng tài khoản thử nghiệm riêng cho khách và quản trị viên.
3. Với vai trò khách, lọc danh mục, chọn sản phẩm, thêm vào giỏ, xác nhận địa chỉ và đặt COD. Với Admin, cập nhật đơn từ xác nhận đến giao. Quay lại tài khoản khách để đọc thông báo và thử gửi đánh giá.
4. Chạy smoke trên cơ sở dữ liệu thử nghiệm và xem kết quả nghiệp vụ. Chạy continuous trong lúc mở monitor để quan sát chỉ số thay đổi. Dừng trình giả lập sau demo và giữ báo cáo JSON ở môi trường thử nghiệm.

## B. Cách đọc minh chứng

Để kiểm tra phiên bản 6, đối chiếu Bảng 5.4 với tệp browser-results.json trong data/catalog/evidence và ca TestDiscovery trong was/tests/integration. Bảng 5.2 mô tả dữ liệu của bộ giả lập ngày 01/12. Bảng 5.3 trình bày số đo tải ngày 30/11. Mỗi bảng có phạm vi và đơn vị đo riêng.

## C. Liên kết bàn giao

Kho Daisy chứa mã nguồn, tài liệu vận hành, giấy phép ảnh và minh chứng kiểm thử. Dùng thư mục tài liệu kỹ thuật để xem cách cấu hình và câu lệnh tương ứng với revision đang chạy. https://github.com/Kroniirys/E-com

---

## D. Từ điển dữ liệu PostgreSQL

### D.1. Tài khoản, phiên và địa chỉ

Phụ lục nhóm các cột cùng kiểu để thuận tiện tra cứu. Mũi tên trỏ từ cột tham chiếu đến bảng đích. Danh sách lấy từ sáu phiên bản migration, gồm cả các cột bổ sung bằng ALTER TABLE [28].

**roles   ·   Khóa chính: id**

uuid – id   •   text – code

**users   ·   Khóa chính: id**

uuid – id, role_id   •   text – email, name, password_hash, status   •   bigint – session_version   •   timestamptz – deleted_at, created_at, updated_at

Khóa ngoại: role_id → roles

**auth_sessions   ·   Khóa chính: id**

uuid – id, user_id   •   bigint – user_version   •   timestamptz – expires_at, revoked_at, created_at

Khóa ngoại: user_id → users

**refresh_tokens   ·   Khóa chính: id**

uuid – id, family_id, replaced_by   •   text – token_hash   •   timestamptz – expires_at, used_at, created_at

Khóa ngoại: family_id → auth_sessions  ·  replaced_by → refresh_tokens

**user_addresses   ·   Khóa chính: id**

uuid – id, user_id   •   text – recipient, phone, address   •   boolean – is_default   •   timestamptz – created_at, updated_at

Khóa ngoại: user_id → users

> Quy tắc • Một người có thể có nhiều địa chỉ. Chỉ mục duy nhất có điều kiện trên user_id chỉ xét dòng được chọn làm mặc định. Nhờ vậy, người dùng có thể chưa có địa chỉ mặc định nhưng không thể có hai địa chỉ mặc định cùng lúc.

---

### D.2. Cấu trúc danh mục và dữ liệu khám phá

Daisy tách sản phẩm khỏi danh mục và hình ảnh. Bảng nối cho phép một mặt hàng thuộc nhiều nhóm. Lượt xem được lưu theo ngày để tính thứ hạng mà không cần giữ từng lần mở trang trong bảng tổng hợp.

**categories   ·   Khóa chính: id**

uuid – id   •   text – name, slug   •   timestamptz – deleted_at, created_at, updated_at   •   bigint – version

**products   ·   Khóa chính: id**

uuid – id   •   text – sku, name, description, status   •   bigint – price_minor, original_price_minor, version   •   timestamptz – deleted_at, created_at, updated_at

**product_images   ·   Khóa chính: id**

uuid – id, product_id   •   text – url, alt   •   integer – sort_order

Khóa ngoại: product_id → products

**product_categories   ·   Khóa chính: product_id, category_id**

uuid – product_id, category_id

Khóa ngoại: product_id → products  ·  category_id → categories

**product_views   ·   Khóa chính: day, product_id**

uuid – product_id   •   date – day   •   bigint – views

Khóa ngoại: product_id → products

**catalog_generation   ·   Khóa chính: id**

boolean – id   •   bigint – version

> Ví dụ • Một ghế vừa thuộc nhóm ghế vừa thuộc nhóm nội thất phòng khách có hai dòng liên kết. Nếu đếm sản phẩm sau khi nối danh mục, cần đếm mã sản phẩm phân biệt để tránh tính hai lần. Các lượt xem trong cùng ngày cùng cập nhật một cặp khóa.

---

### D.3. Kho, giỏ hàng và phiên mua sắm

Số lượng tồn phản ánh trạng thái hiện tại. Nhật ký kho lưu căn cứ đối chiếu từng lần thay đổi. Dòng giỏ biểu diễn hàng đang chọn, còn phiên giỏ dùng để tính tỷ lệ chuyển đổi trong một khoảng thời gian.

**inventory   ·   Khóa chính: product_id**

uuid – product_id   •   bigint – quantity, version   •   timestamptz – updated_at

Khóa ngoại: product_id → products

**inventory_transactions   ·   Khóa chính: id**

uuid – id, product_id, actor_id   •   bigint – delta, before_quantity, after_quantity   •   text – reason, reference   •   timestamptz – created_at

Khóa ngoại: product_id → products  ·  actor_id → users

**carts   ·   Khóa chính: id**

uuid – id, user_id   •   bigint – version

Khóa ngoại: user_id → users

**cart_items   ·   Khóa chính: id**

uuid – id, cart_id, product_id   •   bigint – quantity

Khóa ngoại: cart_id → carts  ·  product_id → products

**cart_sessions   ·   Khóa chính: id**

bigint – id   •   uuid – cart_id, order_id   •   timestamptz – created_at, ended_at

Khóa ngoại: cart_id → carts  ·  order_id → orders

> Đối chiếu • Nếu tồn trước là 12 và biến động là −3, tồn sau phải bằng 9. Khi truy nguyên một lần trừ kho, đối chiếu lý do và mã tham chiếu với đơn. Trường reference là dữ liệu liên hệ nghiệp vụ, không có ràng buộc khóa ngoại tới orders.

---

### D.4. Đơn hàng, chi tiết và lịch sử

Cấu hình cửa hàng cung cấp thông tin cho giao dịch mới. Đơn đã tạo giữ địa chỉ giao nhận, các thành phần tiền và thông tin mã đã áp dụng để người mua có thể tra lại giao dịch kể cả khi thông tin gốc thay đổi.

**store_settings   ·   Khóa chính: id**

boolean – id   •   text – name, currency   •   bigint – shipping_fee_minor   •   timestamptz – updated_at

**orders   ·   Khóa chính: id**

uuid – id, user_id   •   text – status, currency   •   bigint – subtotal_minor, discount_minor, shipping_minor, total_minor, version   •   jsonb – shipping_address, coupon_snapshot   •   timestamptz – created_at, updated_at

Khóa ngoại: user_id → users

**order_items   ·   Khóa chính: id**

uuid – id, order_id, product_id   •   text – sku, name, image_url   •   bigint – quantity, unit_price_minor, line_total_minor

Khóa ngoại: order_id → orders  ·  product_id → products

**order_status_history   ·   Khóa chính: id**

uuid – id, order_id, actor_id   •   text – from_status, to_status, reason   •   timestamptz – created_at

Khóa ngoại: order_id → orders  ·  actor_id → users

> Đối chiếu • Tổng từng dòng bằng số lượng nhân đơn giá khi mua. Cộng các dòng rồi trừ ưu đãi và cộng phí vận chuyển để so với total_minor. Dùng giá trong order_items khi đối soát đơn cũ vì giá trong products có thể đã thay đổi.

---

### D.5. Ưu đãi và đánh giá sau mua

Mã ưu đãi mô tả chính sách, còn lượt sử dụng ghi nhận kết quả áp dụng trong một đơn. Đánh giá liên kết người mua, sản phẩm và đơn để kiểm tra nguồn gốc của nhận xét.

**coupons   ·   Khóa chính: id**

uuid – id   •   text – code, kind, campaign   •   bigint – value, minimum_minor, usage_limit, used_count, version   •   timestamptz – expires_at, deleted_at, created_at, updated_at   •   boolean – enabled

**coupon_usages   ·   Khóa chính: id**

uuid – id, coupon_id, user_id, order_id   •   bigint – discount_minor   •   timestamptz – created_at

Khóa ngoại: coupon_id → coupons  ·  user_id → users  ·  order_id → orders

**reviews   ·   Khóa chính: id**

uuid – id, user_id, product_id, order_id, moderated_by   •   integer – rating   •   text – content, visibility, moderation_reason   •   timestamptz – moderated_at, deleted_at, created_at, updated_at

Khóa ngoại: user_id → users  ·  product_id → products  ·  order_id → orders  ·  moderated_by → users

> Ranh giới kiểm tra • Ba khóa ngoại của người mua, sản phẩm và đơn xác nhận các bản ghi tồn tại. Việc đơn thuộc đúng người mua, chứa đúng sản phẩm và đã giao còn cần được kiểm tra bằng cách nối orders với order_items trong dịch vụ đánh giá.

---

### D.6. Thanh toán và nhận diện yêu cầu gửi lại

Thanh toán biểu diễn nghĩa vụ trả tiền của một đơn. Lần thử ghi nhận một lần xử lý phương thức mô phỏng. Bản ghi chống lặp lưu kết quả của thao tác API để trả lại khi nhận đúng yêu cầu cũ.

**payments   ·   Khóa chính: id**

uuid – id, order_id   •   text – method, status   •   bigint – amount_minor   •   timestamptz – paid_at

Khóa ngoại: order_id → orders

**payment_attempts   ·   Khóa chính: id**

uuid – id, payment_id   •   text – status, failure_code   •   timestamptz – created_at

Khóa ngoại: payment_id → payments

**idempotency_records   ·   Khóa chính: id**

uuid – id, actor_id   •   text – operation, key, payload_hash   •   integer – response_status   •   jsonb – response_body   •   timestamptz – created_at

Khóa ngoại: actor_id → users

> Ví dụ • Một lần thử đã thất bại và một lần thử thành công tạo hai dòng payment_attempts cùng tham chiếu một payment_id. Nếu chỉ đếm số lần thử để tính số đơn đã trả tiền, báo cáo sẽ bị sai.

**Phân biệt hai loại khóa**

Mã lần thử nhận diện một bản ghi nghiệp vụ. Khóa chống lặp nhận diện yêu cầu tạo hoặc xử lý bản ghi đó. Bộ ba actor_id, operation và key giới hạn phạm vi chống lặp. Dấu vết payload_hash giúp phát hiện trường hợp cùng khóa nhưng khác nội dung.

---

### D.7. Sự kiện và hộp thông báo

Ba bảng tương ứng với ba câu hỏi vận hành. Sự kiện đã được chuyển đi chưa? Bộ xử lý nào đã tiếp nhận sự kiện? Thông báo nào hiện thuộc về người dùng? Các mốc này có thể khác nhau khi hàng đợi bị chậm.

**outbox_events   ·   Khóa chính: id**

uuid – id, aggregate_id, claim_token   •   text – aggregate_type, type, correlation_id, last_error   •   integer – version, attempts   •   bigint – aggregate_version   •   jsonb – payload   •   timestamptz – occurred_at, published_at, lease_until, next_attempt_at

**processed_events   ·   Khóa chính: consumer, event_id**

text – consumer   •   uuid – event_id   •   timestamptz – processed_at

**notifications   ·   Khóa chính: id**

uuid – id, user_id, event_id, order_id   •   text – kind, title, body   •   timestamptz – occurred_at, read_at, created_at   •   bigint – aggregate_version

Khóa ngoại: user_id → users  ·  order_id → orders

> Đối chiếu • published_at cho biết sự kiện đã được đánh dấu phát hành. read_at cho biết khách đã đọc thông báo. Một bản ghi đã phát hành chưa đủ để kết luận khách đã đọc hoặc đã nhận được thông báo.

**Cách truy vết một đơn**

Từ mã đơn, tìm các thông báo có order_id tương ứng. Dùng event_id để tra bản ghi sự kiện và các bộ xử lý đã hoàn tất. Đây là liên hệ theo mã sự kiện trong ứng dụng. Các mũi tên khóa ngoại ở trên chỉ liệt kê quan hệ được khai báo trong PostgreSQL.
