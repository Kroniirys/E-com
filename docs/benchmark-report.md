# Benchmark thực tế — Phase 06

Đo local ngày 2026-11-30; đây là số liệu quan sát, không phải SLO hoặc cam kết capacity. Công cụ: k6 chính thức, [image digest](evidence/phase-06/k6-image.txt), [script](../was/tests/load/benchmark.js), [runner](../scripts/verify-phase06.py). Cách chạy ở [handover](handover.md). Theo tài liệu [k6 results](https://grafana.com/docs/k6/latest/get-started/results-output/), summary xuất JSON và các trend avg/P95/P99 được lưu làm nguồn báo cáo.

## Môi trường và phương pháp

Linux x86_64, 8 CPU logical, RAM khoảng23.2GiB; Go1.27.4, Node24.22.3, Docker29.10.0. PostgreSQL17.12, Redis7.4, RabbitMQ4.1; API/worker mỗi process pool tối đa10connection. [Metadata](evidence/phase-06/environment.json). Container không đặt quota CPU/RAM; số đo dùng chung máy với load generator/monitoring, không phải lab năng lực có tài nguyên dành riêng.

Runner tạo thêm100buyer riêng và10product stock100000/product, dùng session/token fixture hợp lệ và địa chỉ riêng cho mỗi buyer. Token/credential chỉ ở file0600 trong /tmp; không export vào kết quả. Fixture không chạy bằng tài khoản/dữ liệu thật. Login là probe có kiểm soát1VU,3request, cách nhau15giây; không vô hiệu rate limit để đo login throughput giả. Các case khác chạy20giây,50/100VU, pause0.2giây mỗi iteration; catalog2request/iteration, checkout2request/iteration, mixed cứ4iteration có1checkout. Checkout key khác theo run/VU/iteration. Cold nghĩa là dọn riêng namespace cache catalog trước run; phần còn lại của run tự warm, không có nghĩa mọi request đều cold. Warm kế tiếp tái dùng cache. Không chạy300VU vì host dùng chung và chưa có ngân sách tài nguyên/SLO cho mức đó.

Lượt đầu9case có HTTP outcome đúng nhưng recovery vượt cửa sổ script60giây; raw giữ tại [attempt01](evidence/phase-06/benchmark-attempt-01/benchmark-run.txt). Mẫu tài nguyên của lượt đó chưa được flush trước timeout, nên không dùng nó làm nguồn bảng dưới. Runner đã sửa để lưu mẫu ngay khi đo và chờ mỗi điều kiện drain hữu hạn300giây (outbox rồi notification, tổng tối đa600giây). Lượt cuối giữ dữ liệu test trước đó thay vì purge DB; snapshot ban đầu sau tạo fixture mới: users=203, products=25, orders=16944, outbox_events=33939. Vì vậy đây không phải benchmark DB rỗng.

## Số đo lượt cuối

Đơn vị latency: millisecond; RPS tính trên thời gian k6 thực tế kể cả pause/graceful completion. Lỗi ngoài dự kiến gồm mọi status ngoài200/201/204; business409 vẫn được đếm riêng trong raw, không âm thầm bỏ qua.

| Case / VU | HTTP request | RPS | Avg | P95 | P99 | Lỗi ngoài dự kiến | Checkout thành công |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| login-1 | 3 | 0.07 | 215.37 | 219.78 | 220.31 | 0.00% | 0 |
| catalog-cold-50 | 9900 | 492.94 | 0.95 | 3.49 | 8.87 | 0.00% | 0 |
| catalog-warm-50 | 9900 | 493.01 | 0.98 | 3.90 | 9.86 | 0.00% | 0 |
| catalog-cold-100 | 19800 | 984.18 | 1.04 | 4.39 | 9.23 | 0.00% | 0 |
| catalog-warm-100 | 19804 | 980.69 | 1.10 | 4.62 | 8.97 | 0.00% | 0 |
| checkout-50 | 9590 | 474.68 | 4.38 | 10.29 | 25.54 | 0.00% | 4795 |
| checkout-100 | 17380 | 859.02 | 15.22 | 50.79 | 105.52 | 0.00% | 8690 |
| mixed-50 | 9732 | 481.74 | 3.00 | 13.59 | 40.73 | 0.00% | 1250 |
| mixed-100 | 19064 | 943.36 | 5.09 | 24.02 | 53.61 | 0.00% | 2405 |

Raw: `evidence/phase-06/k6-*.json` và log cùng tên. Không đặt threshold latency tự nghĩ ra để gắn nhãn pass. Chức năng được kết luận bằng HTTP outcomes và invariant riêng.

## Tài nguyên và async backlog

Giá trị peak được lấy từ mẫu định kỳ khi case đang chạy, không phải peak liên tục của hệ điều hành. CPU Docker100% tương đương khoảng1core, không phải toàn bộ8core host. Memory là phần usage Docker báo tại mẫu.

| Container | CPU peak quan sát | Memory peak MiB |
| --- | ---: | ---: |
| app-1 | 146.08% | 21.82 |
| postgres-1 | 246.72% | 204.10 |
| worker-1 | 32.15% | 13.69 |

API DB pool in-use peak quan sát: 10/10. Outbox pending peak quan sát: 14553; tổng Rabbit ready peak quan sát: 0. Pool/outbox/oldest-age/consumer counters và ready/unacked theo từng queue có trong [raw resource samples](evidence/phase-06/load-resources.json). Khoảng drain sau case cuối tới outbox và notification đầy đủ: 64.20giây; xem [recovery](evidence/phase-06/load-recovery.json). Khoảng chờ300giây mỗi điều kiện là bound của script, không phải SLA được cam kết.

API tiếp nhận giao dịch nhanh hơn worker relay/consumer ở tải này nên notification có thể trễ đáng kể. Không dùng HTTP201 để suy ra async đã xong. Muốn nâng capacity cần đo lại với dataset/tài nguyên/budget riêng và tối ưu relay/query/consumer theo số liệu; kết quả này chưa chứng minh năng lực tải dài hạn.

## Đối chiếu dữ liệu

[invariant SQL](evidence/phase-06/load-invariants.json): stock âm=0, sai tổng order=0, stock lệch movement ledger=0, notification trùng=0, outbox pending=0, thiếu notification order.created=0. Tổng order trong DB tại đối chiếu=34084 (gồm fixture/lượt trước). Kết luận chỉ sau khi hệ thống phục hồi và các giá trị lỗi về0; không xóa backlog để đạt kết quả.
