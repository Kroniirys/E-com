"""Render measured k6 results and resource samples without inventing SLOs."""
from pathlib import Path
import json
import re

root = Path(__file__).resolve().parents[1]
p = root / 'docs/evidence/phase-06'
rows = []
for name in ['login-1', 'catalog-cold-50', 'catalog-warm-50', 'catalog-cold-100', 'catalog-warm-100', 'checkout-50', 'checkout-100', 'mixed-50', 'mixed-100']:
    m = json.loads((p / ('k6-' + name + '.json')).read_text())['metrics']
    latency = m['http_req_duration']
    rows.append(f"| {name} | {m['http_reqs']['count']} | {m['http_reqs']['rate']:.2f} | {latency['avg']:.2f} | {latency['p(95)']:.2f} | {latency['p(99)']:.2f} | {m['unexpected_responses']['value'] * 100:.2f}% | {m.get('completed_checkouts', {}).get('count', 0)} |")
resources = json.loads((p / 'load-resources.json').read_text())
peak = {}
backlog = 0
queue_ready = 0
pool = 0
for sample in resources:
    for raw in sample['docker_stats']:
        row = json.loads(raw)
        name = row['Name'].replace('ecom-phase06-verify-', '')
        entry = peak.setdefault(name, {'cpu': 0.0, 'memory': 0.0})
        entry['cpu'] = max(entry['cpu'], float(row['CPUPerc'].strip('%')))
        value, unit = re.match(r'([0-9.]+)([A-Za-z]+)', row['MemUsage'].split('/')[0].strip()).groups()
        mib = float(value) * {'B': 1 / (1024 * 1024), 'KiB': 1 / 1024, 'MiB': 1, 'GiB': 1024, 'kB': 1000 / (1024 * 1024), 'MB': 1000000 / (1024 * 1024), 'GB': 1000000000 / (1024 * 1024)}[unit]
        entry['memory'] = max(entry['memory'], mib)
    for metric, target in [('ecom_outbox_pending', 'backlog'), ('ecom_db_in_use_connections', 'pool')]:
        match = re.search(r'^' + metric + r' (\d+)', sample['api_metrics'], re.M)
        if match:
            if target == 'backlog': backlog = max(backlog, int(match.group(1)))
            else: pool = max(pool, int(match.group(1)))
    queue_ready = max(queue_ready, sum(int(q['messages_ready']) for q in sample['queues']))
recovery = json.loads((p / 'load-recovery.json').read_text())
dataset = json.loads((p / 'load-dataset.json').read_text())
invariants = json.loads((p / 'load-invariants.json').read_text())
resource_rows = '\n'.join(f"| {name} | {value['cpu']:.2f}% | {value['memory']:.2f} |" for name, value in sorted(peak.items()))
text = f'''# Benchmark thực tế — Phase 06

Đo local ngày 2026-11-30; đây là số liệu quan sát, không phải SLO hoặc cam kết capacity. Công cụ: k6 chính thức, [image digest](evidence/phase-06/k6-image.txt), [script](../was/tests/load/benchmark.js), [runner](../scripts/verify-phase06.py). Cách chạy ở [handover](handover.md). Theo tài liệu [k6 results](https://grafana.com/docs/k6/latest/get-started/results-output/), summary xuất JSON và các trend avg/P95/P99 được lưu làm nguồn báo cáo.

## Môi trường và phương pháp

Linux x86_64, 8 CPU logical, RAM khoảng23.2GiB; Go1.27.4, Node24.22.3, Docker29.10.0. PostgreSQL17.12, Redis7.4, RabbitMQ4.1; API/worker mỗi process pool tối đa10connection. [Metadata](evidence/phase-06/environment.json). Container không đặt quota CPU/RAM; số đo dùng chung máy với load generator/monitoring, không phải lab năng lực có tài nguyên dành riêng.

Runner tạo thêm100buyer riêng và10product stock100000/product, dùng session/token fixture hợp lệ và địa chỉ riêng cho mỗi buyer. Token/credential chỉ ở file0600 trong /tmp; không export vào kết quả. Fixture không chạy bằng tài khoản/dữ liệu thật. Login là probe có kiểm soát1VU,3request, cách nhau15giây; không vô hiệu rate limit để đo login throughput giả. Các case khác chạy20giây,50/100VU, pause0.2giây mỗi iteration; catalog2request/iteration, checkout2request/iteration, mixed cứ4iteration có1checkout. Checkout key khác theo run/VU/iteration. Cold nghĩa là dọn riêng namespace cache catalog trước run; phần còn lại của run tự warm, không có nghĩa mọi request đều cold. Warm kế tiếp tái dùng cache. Không chạy300VU vì host dùng chung và chưa có ngân sách tài nguyên/SLO cho mức đó.

Lượt đầu9case có HTTP outcome đúng nhưng recovery vượt cửa sổ script60giây; raw giữ tại [attempt01](evidence/phase-06/benchmark-attempt-01/benchmark-run.txt). Mẫu tài nguyên của lượt đó chưa được flush trước timeout, nên không dùng nó làm nguồn bảng dưới. Runner đã sửa để lưu mẫu ngay khi đo và chờ mỗi điều kiện drain hữu hạn300giây (outbox rồi notification, tổng tối đa600giây). Lượt cuối giữ dữ liệu test trước đó thay vì purge DB; snapshot ban đầu sau tạo fixture mới: users={dataset['users']}, products={dataset['products']}, orders={dataset['orders']}, outbox_events={dataset['outbox_events']}. Vì vậy đây không phải benchmark DB rỗng.

## Số đo lượt cuối

Đơn vị latency: millisecond; RPS tính trên thời gian k6 thực tế kể cả pause/graceful completion. Lỗi ngoài dự kiến gồm mọi status ngoài200/201/204; business409 vẫn được đếm riêng trong raw, không âm thầm bỏ qua.

| Case / VU | HTTP request | RPS | Avg | P95 | P99 | Lỗi ngoài dự kiến | Checkout thành công |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
{chr(10).join(rows)}

Raw: `evidence/phase-06/k6-*.json` và log cùng tên. Không đặt threshold latency tự nghĩ ra để gắn nhãn pass. Chức năng được kết luận bằng HTTP outcomes và invariant riêng.

## Tài nguyên và async backlog

Giá trị peak được lấy từ mẫu định kỳ khi case đang chạy, không phải peak liên tục của hệ điều hành. CPU Docker100% tương đương khoảng1core, không phải toàn bộ8core host. Memory là phần usage Docker báo tại mẫu.

| Container | CPU peak quan sát | Memory peak MiB |
| --- | ---: | ---: |
{resource_rows}

API DB pool in-use peak quan sát: {pool}/10. Outbox pending peak quan sát: {backlog}; tổng Rabbit ready peak quan sát: {queue_ready}. Pool/outbox/oldest-age/consumer counters và ready/unacked theo từng queue có trong [raw resource samples](evidence/phase-06/load-resources.json). Khoảng drain sau case cuối tới outbox và notification đầy đủ: {recovery['observed_drain_seconds']:.2f}giây; xem [recovery](evidence/phase-06/load-recovery.json). Khoảng chờ300giây mỗi điều kiện là bound của script, không phải SLA được cam kết.

API tiếp nhận giao dịch nhanh hơn worker relay/consumer ở tải này nên notification có thể trễ đáng kể. Không dùng HTTP201 để suy ra async đã xong. Muốn nâng capacity cần đo lại với dataset/tài nguyên/budget riêng và tối ưu relay/query/consumer theo số liệu; kết quả này chưa chứng minh năng lực tải dài hạn.

## Đối chiếu dữ liệu

[invariant SQL](evidence/phase-06/load-invariants.json): stock âm={invariants['negative_stock']}, sai tổng order={invariants['incorrect_order_total']}, stock lệch movement ledger={invariants['stock_ledger_mismatch']}, notification trùng={invariants['duplicate_notification']}, outbox pending={invariants['pending_outbox']}, thiếu notification order.created={invariants['missing_order_notifications']}. Tổng order trong DB tại đối chiếu={invariants['orders']} (gồm fixture/lượt trước). Kết luận chỉ sau khi hệ thống phục hồi và các giá trị lỗi về0; không xóa backlog để đạt kết quả.
'''
(root / 'docs/benchmark-report.md').write_text(text)
print('Rendered benchmark report from raw results')
