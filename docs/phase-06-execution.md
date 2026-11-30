# Checklist thực thi Phase 06

Đầu vào: develop `7db008c`, plan Phase06 và finding BE-R01-01. E-com dùng plan fullstack riêng; gate projects.toml/Task/System Design của workspace TeemStone là N/A theo plan tổng. Không tự approve artifact. Không bổ sung ước lượng thời gian.

1. `was/internal/config/config.go`, `was/internal/httpserver/server.go`, `viewer/nginx.conf`, `docker-compose.yml`: thêm trust boundary proxy tường minh, regression chống giả IP và tách quota.
2. `scripts/verify-phase06.py`, `was/tests/integration/phase06_test.go`: bổ sung security/backup/restore/invariant checks trên project test riêng, không xóa dữ liệu có sẵn.
3. `was/tests/load/benchmark.js`, runner Phase06: tải catalog/login/checkout/mixed 50/100 VU với tài khoản/key riêng; đo thay vì tự đặt SLO.
4. `was/`, `viewer/`, `scripts/run-e2e.py`: chạy build/race/vet/integration/E2E và fault recovery hiện có, lưu evidence Phase06 riêng.
5. `docs/acceptance-matrix.md`, `docs/testing-report.md`, `docs/benchmark-report.md`, `docs/handover.md`: đối chiếu nguồn/test/evidence, ghi limitations và hướng dẫn tái lập.
6. `plans/06-verification-handover-plan.md`, `docs/PROGRESS.md`, `docs/known-issues.md`, `README.md`: cập nhật đúng kết quả; review độc lập, sửa và kiểm lại phần bị ảnh hưởng; dừng container test, giữ volume.

Rollback sửa proxy: bỏ TRUSTED_PROXIES về rỗng sẽ quay lại bỏ qua forwarded header; không bật trust-all. Dữ liệu dùng migration sửa tiến; backup/restore chỉ thực hiện trên DB test cô lập. Không push khi chưa có yêu cầu.

## Implementation Result — Lần 1 (2026-11-30)

Bước1–6 đã hoàn tất. Evidence mới ở docs/evidence/phase-06, không ghi đè Phase01–05. Review độc lập đã sửa các điểm proxy/URL target/guard/repro commands, các regression đều đạt. Xem testing-report, benchmark-report và handover cho kết quả, phạm vi và hạn chế. Không tự approve, commit hoặc push.
