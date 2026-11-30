# Hoàn thiện frontend phục vụ đồ án

Ngày 2026-11-30. Phạm vi theo [plan FE](../plans/07-frontend-polish-plan.md), tiếp nối Base đã hoàn thành 6 phase. Các thay đổi Phase06 chưa commit được giữ nguyên; lượt này tập trung vào Viewer React, không thêm yêu cầu triển khai public hoặc nghiệp vụ backend.

## Giao diện và trải nghiệm đã hoàn thiện

- Giữ tông xanh kem, chuẩn hóa button/input/panel, màu trạng thái, loading, empty state và footer. Hero có minh họa SVG nội bộ, không phụ thuộc mạng/CDN; bỏ nhãn phase kỹ thuật khỏi footer mua sắm.
- Điều hướng có active state, menu mobile mở/đóng bằng bàn phím, Escape từ vùng menu, skip link và focus khi đổi trang. Tên người dùng/danh mục dài được xuống dòng, không đẩy ngang viewport.
- Cửa hàng có nút khám phá, danh mục chọn nhanh, số kết quả thật và bộ lọc có reset. Query/category/sort/page lưu trên URL; reload/back/forward và quay lại từ chi tiết giữ bộ lọc. Reset xóa cả bản nháp tìm kiếm chưa submit.
- Card/ảnh sản phẩm có fallback rõ khi thiếu hoặc lỗi ảnh. Gallery chọn được ảnh bằng thumbnail/bàn phím, biểu thị ảnh đang chọn; không tạo ảnh sản phẩm giả. Ảnh màu hình học trong bài gallery chỉ là fixture kiểm thử, không phải dữ liệu demo công khai.
- Đăng nhập có hiện/ẩn mật khẩu, quay lại sản phẩm/giỏ hàng đang xem và giữ đích khi chuyển sang đăng ký. Đích được giới hạn trong app và theo role; không thay quyền kiểm tra tại server hoặc cách lưu token.
- Giỏ hàng có ảnh, empty state dẫn về mua sắm; giữ quote, xác nhận giá, idempotency và khôi phục yêu cầu cũ. Đơn hàng có tiến trình theo trạng thái thật, không hiển thị các bước hoàn tất giả cho đơn hủy/thất bại.
- Thông báo có dấu chưa đọc, nội dung hướng tới người mua, empty state và đường xem đơn. Không đưa thuật ngữ worker vào luồng người dùng thông thường.
- Quản trị có sidebar trên desktop, tab cuộn ngang trên mobile, active tab đúng cả trang con. Bảng có thể focus/cuộn bằng bàn phím; sidebar đưa mục active vào vùng nhìn thấy. Coupon hiển thị phần trăm/tiền bằng tiếng Việt; review/coupon trống có hướng dẫn rõ, review chưa có điểm không hiển thị điểm 0 như một đánh giá thực.

Không bổ sung wishlist, thanh toán thật, upload ảnh, dashboard giả hoặc số liệu kinh doanh không có trong API.

## Kiểm chứng

| Kiểm tra | Kết quả | Evidence |
| --- | --- | --- |
| OpenAPI validate/generate, ESLint, TypeScript, unit và build | Đạt; 20 unit | [log](evidence/frontend-polish/viewer-check.txt) |
| Prettier check | Đạt | [log](evidence/frontend-polish/format-check.txt) |
| Native E2E trên Chrome/API/DB/Redis/RabbitMQ thật | 7 test trên 6 spec đạt | [log](evidence/frontend-polish/e2e-all.txt) |
| Hai test FE mới | Mobile 320/375px, menu/keyboard/password; URL/filter/gallery/ảnh lỗi/auth-return/checkout/cancel/admin, tên dài 120 ký tự | Cùng log E2E cuối; [ảnh](evidence/frontend-polish/e2e/) |
| Hồi quy Phase01–05 | Foundation/API docs; admin CRUD/profile/address/multi-tab; COD/mock/lost response/replay/cancel; coupon/Delivered/review/moderation/dashboard; notification/read/reload | Cùng log E2E cuối; không nới các assertion tiền/stock/idempotency |
| Bundle Viewer/Nginx | Build và startup đạt | [build](evidence/frontend-polish/docker-build.txt), [startup](evidence/frontend-polish/docker-start.txt) |
| Chrome qua Nginx | 1 test register → address → search → checkout → notification → read/reload/mobile đạt | [log](evidence/frontend-polish/docker-browser.txt) |

Test ảnh chỉ intercept HTTP ảnh fixture, mọi dữ liệu nghiệp vụ vẫn tạo/đọc qua API thật. Không chạy lại toàn bộ Go integration/race trong lượt FE này vì không sửa mã nguồn backend; kết quả backend Phase06 giữ nguyên phạm vi/revision của báo cáo cũ. Không ghi đè evidence Phase01–06.

## Review và sửa lặp

Reviewer độc lập đã rà nguồn và đối chiếu 20 unit, 7 E2E, ảnh mobile. Không còn finding cụ thể cần sửa trong phạm vi đã rà.

- Đã xử lý tràn ngang với tên người dùng/danh mục 120 ký tự liền nhau và bổ sung E2E.
- Đã sửa reset khi input có bản nháp chưa submit nhưng URL query rỗng. [Lượt phát hiện](evidence/frontend-polish/e2e-reset-before.txt) được giữ; lượt đầy đủ cuối đạt, không bỏ assertion.
- Skip link không focus được clip để không xuất hiện như một lớp phủ trong ảnh full-page; vẫn hiện và hoạt động khi được focus. Bảng admin mobile có kiểm tra cuộn ngang bằng bàn phím; ảnh sau cuộn ở E2E là trạng thái kiểm thử, không phải body bị tràn.
- Unit kiểm navigation/auth-return an toàn, gallery chọn ảnh, fallback ảnh lỗi/đổi nguồn và quay lại trang còn dữ liệu khi danh sách giảm số trang.

## Ảnh demo bản đóng gói

- [Cửa hàng desktop](evidence/frontend-polish/store-desktop-final.png) · [Trước hoàn thiện](evidence/frontend-polish/before-desktop.png).
- [Cửa hàng mobile](evidence/frontend-polish/store-mobile-final.png) · [Menu mobile](evidence/frontend-polish/menu-mobile-final.png).
- [Quản trị desktop](evidence/frontend-polish/admin-desktop-final.png) · [Quản trị mobile](evidence/frontend-polish/admin-mobile-overview.png).
- [Gallery fixture](evidence/frontend-polish/e2e/gallery-desktop.png) · [Đơn hàng mobile](evidence/frontend-polish/e2e/order-mobile.png) · [Trường hợp tên dài](evidence/frontend-polish/e2e/long-text-mobile.png).

## Chạy và kiểm tra lại

Khởi chạy cửa hàng như [handover](handover.md), hoặc dùng Vite với API đang chạy theo README. `make viewer-check` và `npm --prefix viewer run format:check` kiểm tra FE. E2E cần schema/queue riêng và binary testscope; dùng `scripts/run-e2e.py` với TEST_DATABASE_URL, TEST_REDIS_URL, TEST_RABBITMQ_URL và browser đã cài theo handover. Runner hiện tự lấy cả spec frontend-polish mới. Không chạy spec trực tiếp lên dữ liệu cần giữ.

Lượt này dùng project `ecom-phase06-fe-demo`, cổng và env riêng ngoài repo; schema/queue test được dọn, named volume vẫn giữ. Source ở branch `feat/frontend-polish`, chưa commit/push. Giao diện vẫn thể hiện giới hạn đồ án: mock payment được ghi rõ, thiếu ảnh có fallback, thông báo cập nhật qua làm mới; không hứa tính năng hoặc năng lực triển khai public chưa có.
