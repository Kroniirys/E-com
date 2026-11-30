# Ma trận nghiệm thu Base — Phase 06

Nguồn: §5 [plan tổng](../plans/00-master-plan.md). Snapshot mã nguồn và môi trường được ghi trong [environment](evidence/phase-06/environment.json) và manifest nguồn ở cùng thư mục evidence. Các kết quả chỉ áp dụng bản mã nguồn đã kiểm chứng; không phải chứng nhận triển khai public.

| Nhóm yêu cầu nguồn | Task | Test/đường kiểm chứng | Evidence Phase06 | Trạng thái |
| --- | --- | --- | --- | --- |
| Architecture, ERD, API, security design | P01-01–05, P06-01/04 | Migration/schema thật; TestImplementedContractMatchesRouter, JWT/RBAC/ownership; đối chiếu architecture/ERD | integration.txt, testing-report | Đạt |
| Docker, config, health, logging, OpenAPI | P01/P05-05, P06-06 | Clean-start, migration/seed, HTTP readiness; router67operation; dependency failure/restart | docker-start.txt, docker-final.txt, docker-verification.json | Đạt |
| Register/login/refresh/logout/change password/RBAC | P02, P06-02/04 | AuthRotationReuseAndRevocation, JWTValidationAndSessionState, ConcurrentRefreshAndLastAdmin; E2E Phase02 | integration.txt, e2e.txt | Đạt |
| User CRUD/status/search/pagination/profile/address | P02, P06-02 | AdminCRUDValidationAndNormalization, HTTPPermissionsCookiesAndOwnership; UI profile/address/nhiều tab | integration.txt, e2e.txt | Đạt |
| Catalog/categories/SKU/images/prices/status/query | P02, P06-02 | CatalogAtomicityVisibilityAndSearch; UI admin CRUD, search/filter/detail | integration.txt, e2e.txt | Đạt |
| Stock adjustment/history/overselling | P02/P03, P06-03 | InventoryConcurrencyIdempotencyAndRollback, StockFiveTwentyBuyers, FirstCartAndAdminAdjustmentRace; SQL ledger sau tải | integration.txt, load-invariants.json | Đạt |
| Cart/order/history/cancel/admin transition | P03, P06-02/03 | CheckoutSnapshotsReplayAndOwnership, SameCartConcurrentKeysAndMutation, CODLifecycleCancelAndFailed; UI order/admin | integration.txt, e2e.txt, native-e2e/restart.json | Đạt |
| COD/mock/attempt/retry/chống thanh toán trùng | P03, P06-02/04 | MockRetryReplayAndCancelRace, ConcurrentPaymentSuccessAndOutboxPrivacy, HTTPStrictContractAndMockDisabled; UI mock failure/success | integration.txt, e2e.txt | Đạt |
| Coupon percentage/fixed/expiry/minimum/limit/status | P04, P06-02/03 | CouponTermsAndRollback, CouponConcurrentLimitSnapshotAndReplay; UI coupon checkout | integration.txt, e2e.txt | Đạt |
| Review rating/content/eligibility/moderation | P04, P06-02/04 | ReviewEligibilityVisibilityAndUnique, RollbackGuardAndModerationHTTP; UI Delivered/review/moderation/XSS | integration.txt, e2e.txt | Đạt |
| Customer/admin UI | P02–05, P06-02 | 5 spec Chrome thật; desktop/mobile, nhiều tab, trạng thái loading/error/ownership qua unit/API | viewer-check.txt, e2e.txt, native-e2e/*.png | Đạt |
| Redis rate limit/cache/invalidation/fallback | P02/P05, P06-03/04 | CacheGenerationLateFillVisibilityFallback, RedisLimitAndUnavailableAuth, TrustedProxyRateIsolation; hai IP container thật | integration.txt, docker-handover.txt, docker-verification.json | Đạt |
| Order/payment/inventory events | P03–05, P06-03 | Outbox privacy/atomic rollback, stale claim, mandatory confirm, publish-before-mark, hai relay | integration.txt | Đạt |
| Notification/mock email/worker/retry/DLQ/dedupe | P05, P06-03 | CommitBeforeAckRedelivery, TransientRetryExhaustionAndDLQRecovery, NotificationDedupeOwnershipAndOrdering; UI read/reload | integration.txt, e2e.txt, docker-verification.json | Đạt |
| Unit/integration/concurrency/E2E/security | P01–06 | Race/vet + integration không skip + browser; dependency scan và secret scan phạm vi ghi rõ | go-race.txt, go-vet.txt, integration.txt, e2e.txt, govulncheck.txt, npm-audit.json, secrets.json | Đạt |
| Prometheus/load/reports/handover | P05/P06-05–07 | Prometheus cả2job up; k6 50/100VU, SQL invariant; seed lặp, backup/restore/hash và restored app readiness | docker-verification.json, k6-*.json, load-resources.json, backup-restore.json; báo cáo benchmark/handover | Đạt |

Đường dẫn evidence tương đối trong bảng nằm tại `docs/evidence/phase-06/`. Tên test rút gọn bỏ prefix `TestPhase0x`. Không có upload, payment tiền thật/refund, nhiều kho/biến thể hoặc triển khai Internet trong phạm vi Base. Các hàng tải/backup đã đối chiếu raw result cuối và invariant; các lượt lỗi ban đầu được giữ riêng trong testing report, không tính thành pass.
