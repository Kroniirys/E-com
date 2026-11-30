# Kết quả kiểm chứng catalog demo

Ngày thực hiện: 30/11/2026. Phạm vi: dữ liệu demo cho đồ án; không thay đổi schema hoặc thêm API nghiệp vụ.

| Kiểm tra | Kết quả |
| --- | --- |
| Snapshot offline Python + Go CLI | PASS: 48 listing, 7 danh mục, 90 ảnh JPEG, SHA-256 khớp; 45.182.061 byte ảnh |
| Preview DB riêng | PASS: dự kiến thêm 7 category/48 product, không ghi dữ liệu |
| Import thật | PASS: tạo 48 product và 90 image row, stock khớp manifest; 44 ledger nhập kho và 4 SKU stock=0 |
| Import lại | PASS: thêm 0 product/category, bỏ qua 48 SKU, không thêm ledger/outbox |
| Integration importer | PASS: preview không ghi, rollback category xung đột, giảm stock 7→6 rồi import lại vẫn 6, skip archived SKU, từ chối Customer |
| Go | `go test ./...`, race package catalogimport, vet importer/CLI và build CLI đạt |
| Viewer | lint, 20 unit tests, TypeScript/build đạt; Docker frontend build thành công |
| HTTP media | PASS: 90/90 ảnh Nginx trả JPEG và hash trùng snapshot |
| Chrome | PASS: 48 SKU qua API; desktop hiển thị 12 card/trang, mobile 390px không tràn ngang; đổi ảnh thứ hai, trang ghi công, không có pageerror |
| Secret scan local | Không có finding theo các pattern và giá trị secret của env test; xem `secret-scan.json` |
| Review độc lập | Sub-agent review chỉ đọc: không phát hiện lỗi chặn; mapping image ID/metadata và giấy phép hiện tại được đối chiếu |

Bằng chứng: `import-results.json`, `database-results.json`, `integration.txt`, `browser-results.json`, `catalog-desktop.png`, `catalog-mobile.png`, `product-gallery.png`. Ảnh minh họa cũng chịu giấy phép và attribution của ABO ở thư mục cha.

Môi trường thử riêng: Compose project `ecom-phase06-catalog-demo`, DB `ecom_phase06_test`, PostgreSQL host port 55476, frontend 18126, API 18125. Private config `/tmp/ecom-catalog-test.env` nằm ngoài repo, không ghi credentials trong evidence. Không sử dụng DB benchmark hoặc DB phát triển hiện có. Bộ seed có sẵn 3 sản phẩm public; vì vậy ảnh chụp storefront hiển thị tổng cộng 51 sản phẩm (48 import + 3 seed).

Lượt Go unit chạy trong sandbox ban đầu bị chặn socket loopback ở hai test listener; đã chạy lại qua cơ chế cấp quyền và toàn bộ Go unit đạt. Không tính lượt bị chặn là pass. Chỉ bổ sung integration test importer, không chạy lại toàn bộ E2E nghiệp vụ Phase01–06 trong đợt dữ liệu này.

Ảnh trên storefront dùng chế độ contain để giữ trọn sản phẩm thay vì cắt mép. Giá/tồn kho giả lập, không phải giá hiện hành hay hàng đang bán của Amazon. Tên tiếng Anh giữ nguyên; không nhập người dùng/đơn hàng/review từ nguồn ngoài. Không commit/push trong lượt này.

Sau kiểm chứng đã dừng container/network của stack test riêng, giữ nguyên named volume chứa DB đã import và private env bên ngoài repo. Có thể mở lại để demo từ thư mục gốc:

```sh
sg docker -c 'docker compose --env-file /tmp/ecom-catalog-test.env -p ecom-phase06-catalog-demo up -d --wait --no-build frontend worker'
# Sau khi healthy: http://127.0.0.1:18126
```
