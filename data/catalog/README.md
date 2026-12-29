# Bộ dữ liệu catalog demo

Chạy `make demo` từ thư mục gốc để nạp bộ ảnh và sản phẩm cùng toàn bộ dữ liệu mẫu. Các bước dùng `importcatalog` bên dưới dành cho việc kiểm tra hoặc nhập riêng vào DB thử nghiệm.

154 sản phẩm thật về nội thất và đồ gia dụng, 14 danh mục, 301 ảnh JPEG nguyên bản (~235,7 MB). Metadata/ảnh từ ABO; **giá VND và tồn kho là giả lập**. Đây là tập con offline, không phải kết nối giá/sản phẩm Amazon trực tiếp.

- `raw/abo-selected.jsonl`: 154 bản ghi gốc được chọn.
- `normalized/products.json`: dữ liệu chuẩn hóa, mapping danh mục, provenance và SHA-256 ảnh.
- `media/`: ảnh local đúng image ID của listing, tối đa 2 ảnh/sản phẩm.
- `licenses/`, `ATTRIBUTION.md`, `SOURCES.md`: giấy phép, ghi công và nguồn đã khảo sát.
- `tools/catalog.py`: tải lại/chuẩn hóa, kiểm tra offline.
- `evidence/`: kết quả kiểm tra thực tế.
- `../../was/cmd/importcatalog`: công cụ Go chuyển manifest thành dữ liệu DB test qua service catalog/inventory hiện có.

Chạy từ thư mục gốc E-com:

```sh
python3 data/catalog/tools/catalog.py validate
# Tải lại tập con từ nguồn chính thức; cần mạng. Không cần chạy khi dùng snapshot có sẵn.
python3 data/catalog/tools/catalog.py collect
cd was
go run ./cmd/importcatalog --validate-only
```

FE tự copy ảnh và attribution khi `npm run dev` hoặc `npm run build`; Docker frontend cũng chứa bộ ảnh. Ảnh phục vụ tại `/catalog-demo/<file>.jpg`, ghi công tại `/catalog-demo/index.html` và liên kết cuối trang.

## Import DB test

Chuẩn bị PostgreSQL local riêng có tên kết thúc `_test`, migrate đủ schema v5, seed store và admin theo hướng dẫn dự án. Công cụ không tạo/reset DB, không tạo tài khoản. Cấu hình `TEST_DATABASE_URL` trong terminal/private env ngoài repo; không commit mật khẩu.

```sh
# Trong was/, sau khi đã đặt TEST_DATABASE_URL (URL PostgreSQL với IP loopback và port rõ ràng)
export APP_ENV=test
# Thay database, admin-email và cổng frontend bằng giá trị thật của DB test của bạn.
go run ./cmd/importcatalog --database ecom_phase06_test --admin-email admin@example.test --image-base-url http://127.0.0.1:18126/catalog-demo
# Chỉ khi preview đúng, thêm --apply để ghi.
go run ./cmd/importcatalog --database ecom_phase06_test --admin-email admin@example.test --image-base-url http://127.0.0.1:18126/catalog-demo --apply
```

Mặc định preview dùng transaction chỉ đọc, đếm bản ghi sẽ thêm/bỏ qua. Bắt buộc `APP_ENV=test`, URL `postgres://`/`postgresql://`, địa chỉ IP loopback (ví dụ `127.0.0.1`), port và `--database` trùng chính xác tên DB `_test`. Không dùng `localhost` hoặc host Docker; chạy công cụ từ host qua cổng PostgreSQL publish local. Từ chối URL có override như `host`, `options`, `search_path`. URL ảnh phải là địa chỉ FE truy cập được từ trình duyệt, không phải URL mạng nội bộ container.

Khi thêm mới, cứ năm sản phẩm có một sản phẩm được đặt giá gốc cao hơn giá bán 25% để minh họa mức giảm 20%.

Import **chỉ thêm mới** SKU `DEMO-ABO-<ASIN>`. SKU đã tồn tại (kể cả archived) được bỏ qua: không sửa mô tả, ảnh, giá hoặc tồn kho; chạy lại không hoàn kho sau checkout. Category `demo-*` xung đột tên/archived làm cả import thất bại. Tất cả thay đổi trong một transaction, gồm stock ledger và outbox qua service hiện có. Không chạm tài khoản/đơn hàng/review. Lỗi rollback toàn lượt.

Đổi URL ảnh sau lần import đầu không tự cập nhật SKU cũ. Muốn dùng cổng khác, dùng DB test mới hoặc chỉnh sản phẩm có chủ đích qua admin. Không có lệnh xóa dữ liệu hàng loạt trong công cụ này.

## Kiểm chứng lại trên frontend đang chạy

Sau khi import, từ thư mục gốc (đã cài dependencies trong `viewer/` và Chrome):

```sh
node data/catalog/tools/verify-demo.mjs http://127.0.0.1:18126
# Có thể đặt CHROME_PATH nếu Chrome nằm ở đường dẫn khác.
```

Lệnh đối chiếu 154 SKU và URL ảnh qua API, tải và kiểm SHA-256 đủ 301 ảnh qua HTTP, kiểm desktop/mobile/gallery/ghi công; ghi JSON và screenshot trong `evidence/`. Dùng đúng origin đã truyền khi import. Tên hiển thị gồm nhóm tiếng Việt, thương hiệu và mã rút gọn. Mô tả giữ tên gốc để đối chiếu. Mở trang chi tiết trong bài kiểm tra sẽ ghi một lượt xem. Snapshot hiện có quạt điện và dụng cụ bếp, chưa có máy lạnh/máy giặt/tủ lạnh nguyên chiếc.
