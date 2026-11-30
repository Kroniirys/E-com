---
title: "Hoàn thiện frontend phục vụ đồ án"
artifact: implementation-plan
role: frontend
status: draft
version: 0.1
owner: "datnguyen <dat01687241584@gmail.com>"
last_updated: 2026-11-30
---

# Hoàn thiện frontend phục vụ đồ án

Đầu vào: UI và nghiệp vụ Base đã hoàn thành6phase; yêu cầu mới là trau chuốt FE cho đồ án cá nhân, không mở rộng vận hành production hoặc thêm nghiệp vụ backend. Các thay đổi Phase06 chưa commit được giữ nguyên. Không bổ sung ước lượng thời gian. Plan này thay hướng mở rộng staging/bán hàng thật được đề xuất trước đó.

1. `viewer/src/App.tsx`, `styles.css`, `ui.tsx`: chuẩn hóa bố cục, điều hướng active/mobile, skip link, loading/empty/status và bảng/form responsive.
2. `viewer/src/catalog-filters.ts`, `viewer/src/pages/CatalogPage.tsx`, `ProductPage.tsx`, component ảnh/gallery: hero minh họa bằng SVG, tìm/lọc có reset, product card và fallback ảnh, gallery chọn ảnh và trạng thái mua hàng rõ ràng. Không dùng ảnh giả làm ảnh sản phẩm thật.
3. `AuthPage.tsx`, `NotificationsPage.tsx`, `OrdersPage.tsx`, `AdminPage.tsx`, `CartPage.tsx`, `ProductReviews.tsx`, `EngagementAdmin.tsx`: form đăng nhập dễ dùng, nội dung phù hợp người mua, empty state có hướng đi tiếp, tiến trình đơn hàng và navigation quản trị rõ active state. Giữ logic quyền/idempotency/checkout server.
4. `viewer/src/*.test.tsx`, `viewer/e2e/`: thêm regression cho hành vi gallery/mobile/filter, chạy lại luồng customer/admin và kiểm tra tràn ngang/bàn phím. Evidence riêng tại `docs/evidence/frontend-polish`, không ghi đè evidence Phase01–06.
5. `docs/frontend-polish.md`: ghi thay đổi, kết quả và review độc lập. Kiểm format/lint/typecheck/unit/build, toàn bộ E2E và screenshot desktop/mobile trên API thật; dọn môi trường test, giữ volume. Không tự commit/push.

Nguồn quy tắc: E-com là React độc lập, không áp convention Svelte/i18n en/kr của ontune-viewer. UI dùng tiếng Việt theo hệ thống hiện có; comment mã nguồn bằng tiếng Anh. Không tự approve artifact.

## Implementation Result

### Lần 1 (2026-11-30)

Đã hoàn thiện bước 1–5. Đạt 20 unit, lint/typecheck/build/contract/format, 7 E2E native và 1 E2E qua Nginx bundle mới. Review độc lập đã xử lý long text/reset draft/skip-link capture; không còn finding cụ thể trong phạm vi. Đã đối chiếu ảnh desktop/mobile và giữ nguyên luồng transaction/idempotency/quote/ownership. [Báo cáo và ảnh](../docs/frontend-polish.md). Không thêm dependency hay sửa API backend; không tự approve, commit hoặc push.
