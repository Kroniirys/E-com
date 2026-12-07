# Ma trận đối chiếu nguồn

| Nội dung | Vị trí trong báo cáo | Căn cứ |
| --- | --- | --- |
| Vai trò, chức năng, giới hạn cửa hàng | Chương 1 và Chương 3 | [Yêu cầu](../../docs/requirements.md), [hợp đồng API](../../was/api/openapi.yaml) |
| Kiến trúc, mô hình giao dịch và sự kiện | Chương 2 và Chương 3 | [Kiến trúc](../../docs/architecture.md), [migration](../../was/migrations), [trạng thái đơn](../../docs/order-payment-state-machine.md), [sự kiện](../../docs/events.md) |
| Công nghệ, cấu hình và vận hành | Chương 2 và phụ lục | Tài liệu chính thức [9]–[25] trong danh mục tham khảo, [Manifest WAS](../../was/go.mod), [manifest Viewer](../../viewer/package.json), [Compose](../../docker-compose.yml), [cấu hình](../../docs/configuration.md) |
| Dữ liệu demo và giấy phép | Chương 4 | [Catalog](../../data/catalog/README.md), [ghi công](../../data/catalog/ATTRIBUTION.md) |
| Kiểm thử và phục hồi Phase 06 | Chương 4 và Chương 5 | [Báo cáo](../../docs/testing-report.md), [ma trận nghiệm thu](../../docs/acceptance-matrix.md), [benchmark](../../docs/benchmark-report.md) |
| Monitor và giả lập | Chương 4 và Chương 5 | [Monitor](../../docs/monitoring.md), [evidence monitor](../../docs/evidence/monitoring/README.md), [evidence simulator](../../docs/evidence/simulator/README.md) |

Đối chiếu migration hiện hành khi mô tả schema. Các kết quả Phase 06, simulator và ảnh giao diện được ghi theo từng lượt. Ảnh monitor Daisy dùng chế độ minh họa trạng thái lỗi với snapshot đã lưu.

Ảnh Chương 4 phản ánh giao diện trong workspace sau khi thống nhất màu Daisy trên nền revision `7e0edc6`. Dữ liệu cửa hàng và đơn được cấp qua fixture trình duyệt.
