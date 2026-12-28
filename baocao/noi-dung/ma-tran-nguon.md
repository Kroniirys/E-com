# Ma trận đối chiếu nguồn

| Nội dung | Vị trí trong báo cáo | Căn cứ |
| --- | --- | --- |
| Vai trò, chức năng, giới hạn cửa hàng | Chương 1 và Chương 3 | [Yêu cầu](../../docs/requirements.md), [hợp đồng API](../../was/api/openapi.yaml) |
| Kiến trúc, mô hình giao dịch và sự kiện | Chương 2 và Chương 3 | [Kiến trúc](../../docs/architecture.md), [migration](../../was/migrations), [trạng thái đơn](../../docs/order-payment-state-machine.md), [sự kiện](../../docs/events.md) |
| Công nghệ, cấu hình và vận hành | Chương 1 và phụ lục | Tài liệu chính thức [9]–[25] trong danh mục tham khảo, [Manifest WAS](../../was/go.mod), [manifest Viewer](../../viewer/package.json), [Compose](../../docker-compose.yml), [cấu hình](../../docs/configuration.md) |
| Dữ liệu demo và giấy phép | Chương 3 | [Catalog](../../data/catalog/README.md), [ghi công](../../data/catalog/ATTRIBUTION.md) |
| Kiểm thử và phục hồi Phase 06 | Chương 3 | [Báo cáo](../../docs/testing-report.md), [ma trận nghiệm thu](../../docs/acceptance-matrix.md), [benchmark](../../docs/benchmark-report.md) |
| Monitor và giả lập | Chương 3 | [Monitor](../../docs/monitoring.md), [evidence monitor](../../docs/evidence/monitoring/README.md), [evidence simulator](../../docs/evidence/simulator/README.md) |

Đối chiếu migration hiện hành khi mô tả schema. Các kết quả Phase 06, simulator và ảnh giao diện được ghi theo từng lượt. Ảnh monitor Daisy dùng chế độ minh họa trạng thái lỗi với snapshot đã lưu.

Đợt thăm dò dùng [kết quả 20 giây](../minh-chung/k6-20261228/README.md). Mục 3.11 sử dụng [27 lượt chạy 60 giây](../minh-chung/mixed-v6/README.md). Mỗi cấu hình lặp ba lần. Xem [tổng hợp](../minh-chung/mixed-v6/summary.csv) và [đối chiếu CSDL](../minh-chung/mixed-v6/database-check.txt).
