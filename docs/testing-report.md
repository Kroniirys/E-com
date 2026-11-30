# Báo cáo kiểm thử tổng hợp — Phase 06

Ngày 2026-11-30. Nguồn đầu vào develop `7db008c`; thực thi trên working tree branch `feat/phase-06-verification-handover`. Chưa commit/push Phase06. [Môi trường](evidence/phase-06/environment.json), manifest nguồn và [tổng kết máy đọc được](evidence/phase-06/verification.json) ghi rõ snapshot; không gắn kết quả này cho mọi revision tương lai.

## Kết quả nghiệm thu

Phạm vi Base của6phase đã được kiểm chứng trên môi trường development cô lập. [Ma trận](acceptance-matrix.md) phủ toàn bộ §5 plan tổng. Không còn finding bắt buộc đang mở trong phạm vi đã rà. Đây là kết luận kiểm chứng kỹ thuật của agent, không tự chuyển artifact sang approved và không thay nghiệm thu phát hành public.

| Nhóm | Kết quả | Evidence |
| --- | --- | --- |
| Go unit/race |21test PASS, count=1, không lấy cache test làm lượt chạy mới | [raw](evidence/phase-06/go-race.txt) |
| Go vet/build | PASS;6runtimebinary và testscope helper; loadfixture build riêng | [vet](evidence/phase-06/go-vet.txt), [build](evidence/phase-06/build.txt), [load helper](evidence/phase-06/load-build.txt) |
| PostgreSQL/Redis/RabbitMQ integration |42test PASS, không skip; dùng schema/queue riêng | [raw](evidence/phase-06/integration.txt) |
| Viewer/contract | OpenAPI validate/generate, lint/typecheck/build,13unit và format PASS | [checks](evidence/phase-06/viewer-check.txt), [format](evidence/phase-06/viewer-format.txt) |
| Native Chrome E2E |5spec PASS; đăng ký/auth/profile/address/admin/catalog/inventory/COD/mock/coupon/review/notification/dashboard; Phase05 kiểm lại sau bổ sung search | [suite](evidence/phase-06/e2e.txt), [recheck](evidence/phase-06/e2e-phase05-final.txt), [ảnh](evidence/phase-06/native-e2e/) |
| Nginx Docker Chrome | PASS register→address→search→checkout→notification→read/reload/mobile | [raw](evidence/phase-06/docker-browser.txt), [mobile](evidence/phase-06/docker-browser/notifications-mobile.png) |
| Docker fault/recovery |9check PASS: broker/Redis/PG/worker interruption, duplicate, volume/read-state restart, Prometheus | [JSON](evidence/phase-06/docker-verification.json) |
| API kill/restart | PASS exact response replay/order1/stock trừ1/cart trống | [JSON](evidence/phase-06/native-e2e/restart.json) |
| Proxy/setup/scope | Unit config/router, integration login/refresh/direct spoof,2IP container thật;4Python unit PASS | [scope/setup](evidence/phase-06/scope-tests.txt), [Docker](evidence/phase-06/docker-handover.txt) |
| Migration/seed/backup | Schema4 không ready với app schema5; upgrade giữ price/stock; seed lặp2lần không thay rows; pg_dump/restore28bảng có count+content hash khớp và API chạy trên DB phục hồi | [integration](evidence/phase-06/integration.txt), [backup](evidence/phase-06/backup-restore.json) |
| k6 |9case cuối: catalog cold-start/warm, checkout, mixed50/100VU và login probe;0HTTP outcome ngoài dự kiến, invariant SQL đều0 | [báo cáo](benchmark-report.md), [SQL](evidence/phase-06/load-invariants.json) |

Schema hiện tại vẫn v5,27bảng ứng dụng; backup28bảng gồm schema_migrations. OpenAPI0.5.0 có67operation hiện thực (2route mock có điều kiện); contract/router được đối chiếu tự động. Không thêm module/endpoint nghiệp vụ mới chỉ để tăng số lượng.

## Bảo mật và lỗi đã sửa

- BE-R01-01 đã đóng: native mặc định bỏ qua forwarded header; Compose chỉ trust frontend /32 trên network riêng; Nginx overwrite nguồnIP. Hai khách không chia chung quota do IP container; direct spoof không đổi bucket. Vite chỉ là development proxy, không tự đưa vào trust boundary.
- Go dependency scan ban đầu có9symbol warnings; đã nâng quic-go0.59.1, x/net0.62.0, x/crypto0.59.0, x/text0.44.0 và dependency sync theo yêu cầu. Lượt cuối không còn cảnh báo symbol/package/module theo [govulncheck](evidence/phase-06/govulncheck.txt); [lượt trước](evidence/phase-06/govulncheck-before.txt) giữ nguyên. Công cụ theo [hướng dẫn Go chính thức](https://go.dev/doc/tutorial/govulncheck).
- npm audit0vulnerability tại thời điểm chạy: [JSON](evidence/phase-06/npm-audit.json). Không suy ra mọi phiên bản tương lai vẫn an toàn.
- JWT issuer/audience/expiry/signature/session version, rotation/reuse/revocation, RBAC/last-admin và IDOR được kiểm bằng integration. Origin/CORS/cookie/header, mass assignment/strict input, mock-disabled, input quá1MiB và SQL search payload có negative tests. Review/product chứa HTML onerror được hiển thị plaintext, không tạo img/script hoặc chạy handler trong Chrome.
- Setup mới tạo ngẫu nhiên cả PostgreSQL/JWT/RabbitMQ/demo passwords, file0600 và từ chối ghi đè. Không sửa credential của .env/volume có sẵn.
- Secret scan cục bộ kiểm file tracked/unignored và toàn bộ reachable Git blobs theo private-key/provider-token/JWT patterns, đối chiếu secret ngẫu nhiên của env test; không in giá trị. [Kết quả](evidence/phase-06/secrets.json). Không có entropy/provider-validation nên không gọi đây là bảo đảm tuyệt đối không còn secret. Container Gitleaks mount toàn repo bị automatic approval review từ chối vì rủi ro truy cập source/secret; không chạy lại qua đường vòng hoặc gửi dữ liệu ra ngoài.
- Không chạy OS-image CVE scanner hay pentest môi trường public; TLS/public proxy chain không nằm trong lab local này. Mã nguồn vẫn buộc TLS và cấm mock khi APP_ENV=production theo config tests.

## Lượt lỗi và sửa lặp

1. E2E đầu thiếu browser Playwright trên máy; raw [giữ lại](evidence/phase-06/e2e-browser-missing.txt). Runner đã dùng Chrome có sẵn/biến override, toàn suite chạy lại đạt.
2. Review độc lập phát hiện script restore chọn nhầm URL nguồn khi không có query và guard target benchmark quá rộng. Đã dùng parse/rebuild URL, ràng buộc DB/host/port/options và EXPECTED_LOAD_DATABASE; regression URL có/không query, sai DB/host/port/schema và setup không ghi đè đạt.
3. Benchmark đầu HTTP đạt nhưng drain vượt60giây và resource chưa flush; giữ [raw](evidence/phase-06/benchmark-attempt-01/benchmark-run.txt). Lượt cuối lưu mẫu trong lúc đo và có bound mỗi điều kiện300giây. Dữ liệu fixture cũ giữ nguyên; dataset cuối được báo đúng. Worker cần khoảng64.20giây drain sau tải: đây là hạn chế đo được, không che bằng xóa backlog hoặc tự đặt SLA.
4. Docker browser đầu giả định Halo luôn nằm trang catalog đầu; sau tải có25product nên timeout. [Raw](evidence/phase-06/docker-browser-first.txt) giữ nguyên; test đã tìm Halo qua UI rồi checkout, kiểm lại cả native và Docker đạt.

## Giới hạn kết luận

Không có latency SLO được giao. Benchmark ngắn, host dùng chung,50/100VU không phải cam kết tải dài hạn;300VU chưa chạy. Notification có thể chậm dưới tải vì relay xử lý chậm hơn API tiếp nhận, dù dữ liệu/outbox được giữ và cuối cùng xử lý đủ. Mock email chỉ console; không có thanh toán tiền thật/refund/upload/multiwarehouse/public deployment trong Base. Tài liệu [handover](handover.md) và [known issues](known-issues.md) giữ các giới hạn này.

Dữ liệu PostgreSQL/Redis/RabbitMQ test tách khỏi môi trường cần giữ; schema native được dọn, containers/network test được dừng/dọn và named volumes giữ lại sau khi chốt. Không reset/prune hoặc ghi đè evidence Phase01–05. Không commit/push khi chưa có yêu cầu.
