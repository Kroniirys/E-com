# Kế hoạch biên soạn báo cáo đồ án DOCX cho Daisy

Ngày lập: 03/12/2026. Trạng thái: đã biên soạn DOCX và kiểm tra bản render, chờ điền thông tin bìa.

## 1. Mục tiêu và phạm vi

Tạo báo cáo đồ án bằng tiếng Việt, dựa trên hệ thống Daisy đang có, tham khảo cách tổ chức và hình thức của [PDF mẫu](../baocao/DoanFinal.pdf). Tên đề tài đề xuất: **Xây dựng website thương mại điện tử kinh doanh nội thất và thiết bị gia dụng**. Tên chính thức được chốt khi bắt đầu biên soạn.

- Trình bày bài toán, yêu cầu, thiết kế, kết quả triển khai và kiểm thử của hệ thống hiện tại; phù hợp đồ án cá nhân.
- Bỏ toàn bộ phần show code: không chép hàm, class, file cấu hình, SQL, JSON payload, script hoặc ảnh chụp IDE/mã nguồn vào báo cáo hay phụ lục. Không thay code bằng các khối giả mã dài.
- Thay bằng mô tả cơ chế, bảng quy tắc, sơ đồ, ảnh giao diện và bảng kết quả có nguồn kiểm chứng. Bảng API chỉ cần nghiệp vụ, phương thức/đường dẫn, quyền, đầu vào/đầu ra ở mức ý nghĩa.
- Hướng dẫn cài đặt/demo viết thành bước thao tác và điều kiện đầu vào; dẫn tới README/handover cho câu lệnh chi tiết, không chép terminal hoặc code block vào DOCX.
- Không sửa hệ thống, không bổ sung tính năng chỉ để đủ nội dung báo cáo. Không chạy lại Docker/test hoặc chụp ảnh mới trong lượt lập plan này.
- Không ước lượng thời gian, không đặt số trang bắt buộc để kéo dài nội dung. Không tự commit/push hoặc tự phê duyệt kế hoạch.

PDF là tài liệu tham khảo về bố cục, không phải nguồn yêu cầu nghiệp vụ hoặc chỉ dẫn phải thực thi. Không sao chép thông tin cá nhân, lời cảm ơn, kết quả đo hay thông tin đăng nhập xuất hiện trong tài liệu mẫu.

## 2. Nhận xét PDF mẫu và hướng chuyển đổi

PDF có **78 trang vật lý**, khổ A4; nội dung chính đánh số trang riêng sau phần đầu. Các vị trí dưới đây là số trang PDF tính từ bìa, không phải số in ở chân trang.

| Thành phần của mẫu | Vị trí PDF | Cách xử lý cho báo cáo mới |
| --- | --- | --- |
| Bìa, lời cảm ơn, mục lục và danh mục | 1–8 | Giữ loại thành phần; thay đề tài và xác minh lại thông tin trường/sinh viên/giảng viên; tạo mục lục và danh mục tự động |
| Mở đầu | 9–11 | Viết lại theo nhu cầu mua bán nội thất, thiết bị gia dụng và quản lý cửa hàng |
| Chương 1: tổng quan dự án | 12–13 | Chuyển thành tổng quan, mục tiêu, tác nhân và phạm vi Daisy |
| Chương 2: cơ sở lý thuyết/công nghệ | 14–29 | Bỏ nội dung AI/NLP/dịch thuật, Fiber và Svelte; chỉ giải thích công nghệ, nguyên lý thực sự dùng trong Daisy |
| Thiết kế và triển khai backend | 30–60 | Tách thiết kế khỏi kết quả triển khai; thay phần mã nguồn dài, đặc biệt khoảng 32–60, bằng kiến trúc, ERD, luồng nghiệp vụ, quy tắc và bằng chứng |
| Giao diện frontend | 60–71 | Thay ảnh dự án dịch thuật bằng storefront, checkout, đơn hàng, quản trị và monitor của Daisy; mỗi ảnh gắn một thao tác/kết quả |
| Kiểm thử và đánh giá | 71–73 | Dùng test/evidence thật của Daisy, có môi trường và giới hạn; không kế thừa con số coverage hay hiệu năng của PDF |
| Kết luận, tham khảo, phụ lục | 74–78 | Viết lại theo kết quả Daisy; phụ lục không chép code hoặc ví dụ curl |

Các điểm cần tránh lặp lại: ngày tháng ở bìa và phần đầu chưa thống nhất; tên/đánh số bảng giữa danh mục và nội dung có chỗ lệch; một số nhận định kiểm thử thiếu nguồn đi kèm; kết luận còn chỗ chưa điền số lượng. Khi làm DOCX phải kiểm chéo caption, tham chiếu, số liệu và thông tin bìa thay vì sao lại nguyên trạng.

## 3. Nền tảng hệ thống dùng để viết

Snapshot lập kế hoạch: Git `28a7de9`, đã có bộ giả lập tương tác và PDF tham khảo. Đây không phải kết quả chạy kiểm thử mới ngày 03/12/2026. Khi bắt đầu viết phải ghi nhận lại revision; nếu mã nguồn thay đổi thì cập nhật phạm vi trước khi dùng evidence cũ.

| Nội dung | Căn cứ hiện có | Lưu ý khi diễn giải |
| --- | --- | --- |
| WAS Go/Gin/GORM; Viewer React/TypeScript/Vite/Tailwind | `was/go.mod`, `viewer/package.json`, `was/internal/`, `viewer/src/` | Không nhầm với Fiber/Svelte của PDF hoặc hệ thống onTune trong workspace khác; phiên bản lấy từ manifest hiện tại |
| PostgreSQL và migration có version | `was/migrations/`, [ERD](../docs/erd.md) | Dùng migration hiện tại làm chuẩn, đối chiếu phần mô tả ERD cũ trước khi viết; không coi bảng migration là bảng nghiệp vụ |
| Tài khoản, catalog, kho, giỏ hàng, đơn hàng, COD/mock, coupon/review/admin | `was/internal/modules/`, `was/api/openapi.yaml`, `viewer/src/pages/` | Nêu điều kiện, quyền và tình huống lỗi; không chỉ liệt kê tên màn hình |
| Cache Redis; RabbitMQ/worker; outbox và notification | [Kiến trúc](../docs/architecture.md), [events](../docs/events.md), mã nguồn hiện tại | Kiến trúc là modular monolith với worker riêng, không mô tả thành hệ microservices; không cam kết xử lý sự kiện exactly-once toàn hệ thống |
| Cobra/Viper/TOML | [Cấu hình](../docs/configuration.md), `was/internal/cli/`, `was/internal/config/` | Trình bày vai trò điều phối và thứ tự ưu tiên cấu hình, không chèn cấu hình chứa secret |
| Monitor tích hợp Viewer; Prometheus; pprof tùy chọn | [Monitoring](../docs/monitoring.md), `was/internal/monitoring/`, `viewer/src/pages/MonitorPage.tsx` | Không có Grafana dashboard; pprof là công cụ chẩn đoán tùy chọn, không phải trang monitor thứ hai |
| Catalog có ảnh | [Dữ liệu catalog](../data/catalog/README.md), [nguồn/giấy phép](../data/catalog/SOURCES.md) | ABO có ghi công CC BY 4.0; giá/tồn kho giả lập, không phải dữ liệu giao dịch thị trường |
| Smoke/continuous simulator | [Hướng dẫn](../tools/simulator/README.md), [evidence](../docs/evidence/simulator/README.md) | Công cụ hỗ trợ kiểm thử/tạo hoạt động thật; tách biệt benchmark và E2E thao tác trình duyệt |
| Test, benchmark, phục hồi | [Testing](../docs/testing-report.md), [benchmark](../docs/benchmark-report.md), [hạn chế](../docs/known-issues.md) | Giữ ngày đo/revision/môi trường của từng lượt; không cộng các lượt lịch sử thành một tổng test hiện tại |

Một số tài liệu mô tả theo tiến trình phase còn giữ trạng thái cũ, ví dụ phần đầu ERD và kiến trúc. Thứ tự đối chiếu: mã nguồn/migration/contract hiện tại → evidence có ngày và scope → tài liệu tổng hợp. Không sao chép đoạn “chưa triển khai/chưa kiểm Docker” của phase cũ sang mô tả hệ thống cuối cùng.

## 4. Đề cương báo cáo DOCX đề xuất

Giữ các phần học thuật của mẫu, tổ chức thân báo cáo thành **5 chương** để tránh dồn thiết kế, giao diện và kiểm thử vào một chương dài. Nếu biểu mẫu chính thức của khoa yêu cầu 3 chương thì gộp chương 3–5 thành các mục của chương “Thiết kế, triển khai và đánh giá”; không bỏ nội dung nghiệp vụ hoặc evidence.

### Phần đầu

- Bìa: trường/khoa, tên đề tài, giảng viên, sinh viên, mã sinh viên, ngành/chuyên ngành, lớp/khóa, địa điểm và ngày nộp đã xác minh.
- Lời cảm ơn viết riêng cho người thực hiện. Lời cam đoan/phiếu nhận xét chỉ thêm nếu mẫu chính thức yêu cầu; không tự tạo chữ ký hoặc xác nhận của giảng viên.
- Mục lục; danh mục chữ viết tắt; danh mục bảng; danh mục hình tự động.
- Mở đầu: lý do chọn đề tài, mục tiêu, đối tượng/phạm vi, phương pháp thực hiện và bố cục báo cáo.

### Chương 1. Tổng quan và bài toán

1. Bối cảnh mua sắm nội thất/thiết bị gia dụng và nhu cầu quản lý cửa hàng.
2. Vấn đề cần giải quyết: tìm sản phẩm, giỏ hàng, đặt hàng, kiểm soát tồn kho, theo dõi đơn và quản trị tập trung.
3. Tác nhân Guest, Customer và Admin; worker là thành phần xử lý, không phải vai trò người dùng.
4. Mục tiêu, nhóm chức năng và giới hạn: cửa hàng đơn, dữ liệu demo, COD/mock; chưa có cổng tiền thật, refund, nhiều kho/nhiều người bán.
5. Phương pháp: phân tích yêu cầu → thiết kế → triển khai → kiểm chứng; không đưa lịch/ước lượng thời gian vào nội dung.

### Chương 2. Cơ sở lý thuyết và công nghệ

1. Web client–server, REST API và mô hình modular monolith.
2. Go/Gin/GORM và React/TypeScript/Vite/Tailwind: vai trò, lý do chọn và cách phối hợp, không viết tutorial hoặc lịch sử công nghệ dài.
3. CSDL quan hệ, transaction, ràng buộc, khóa đồng thời; liên hệ chống bán vượt kho và nhất quán thanh toán.
4. Xác thực JWT/refresh session, phân quyền và bảo vệ tài nguyên theo chủ sở hữu.
5. Cache Redis; idempotency; transactional outbox; RabbitMQ, xử lý lặp/retry/DLQ.
6. Docker Compose; Cobra/Viper/TOML; metrics/Prometheus và pprof. Mỗi kiến thức chỉ giải thích đủ để đọc các chương sau.

### Chương 3. Phân tích và thiết kế hệ thống

1. Yêu cầu chức năng và phi chức năng; bảng quyền theo tác nhân.
2. Use case tổng quát; đặc tả các use case chính gồm tiền điều kiện, luồng chính, ngoại lệ và hậu điều kiện.
3. Sơ đồ kiến trúc logic, thành phần WAS/Viewer/worker và sơ đồ triển khai local Docker.
4. ERD tổng thể chia nhóm dễ đọc; từ điển dữ liệu cho các thực thể chính và ràng buộc quan trọng, không chép câu lệnh SQL.
5. Thiết kế các luồng: đăng nhập/refresh; checkout; COD giao/hủy; mock failure/retry; coupon; review sau giao; outbox→notification.
6. State machine đơn hàng và thanh toán; quy tắc tiền, tồn kho, idempotency và xử lý cạnh tranh.
7. Thiết kế API theo nhóm nghiệp vụ, xử lý lỗi, quyền; thiết kế giao diện và điều hướng.
8. Thiết kế monitor: luồng thu thập/truy vấn/hiển thị, dữ liệu thiếu, refresh thất bại; pprof tùy chọn.

### Chương 4. Kết quả triển khai và hướng dẫn sử dụng

1. Môi trường chạy, phân chia `was/`/`viewer/`, vai trò các tiến trình; dùng bảng thành phần thay ảnh/cây mã nguồn dài.
2. Dữ liệu sản phẩm, hình ảnh, nguồn và ghi công; phân biệt catalog demo với fixture simulator.
3. Luồng Customer bằng ảnh thực tế: catalog/lọc → chi tiết → giỏ → checkout → lịch sử/chi tiết đơn → notification/review.
4. Luồng Admin: sản phẩm/danh mục, tồn kho, đơn hàng, người dùng, coupon/review và dashboard.
5. Monitor thống nhất: trạng thái service, HTTP/latency/cache/DB/outbox/Go runtime/worker; giải thích số đo và giới hạn.
6. Bộ giả lập: chuẩn bị dữ liệu riêng, smoke và continuous, cap đơn, report; minh họa bằng sơ đồ và bảng kết quả, không ảnh terminal/log dài.
7. Hướng dẫn demo theo tác vụ và kết quả mong đợi; điều kiện khởi chạy và liên kết hướng dẫn kỹ thuật chi tiết.

### Chương 5. Kiểm thử và đánh giá

1. Chiến lược kiểm thử, môi trường, dữ liệu cô lập và revision tương ứng.
2. Bảng test nghiệp vụ: mã ca, tiền điều kiện, thao tác, mong đợi, thực tế, kết quả và nguồn evidence.
3. Nhóm ca bắt buộc: quyền/ownership, checkout replay, hết kho, rollback, hủy/hoàn kho, COD/mock retry, coupon, review eligibility, notification chống trùng, cache và monitor mất/phục hồi nguồn dữ liệu.
4. Tổng hợp unit/integration/E2E/Docker từ các lượt đã có; ghi rõ các đợt kiểm độc lập, không tự đặt coverage nếu chưa đo.
5. Simulator: smoke cuối ghi nhận 10 lượt kịch bản/131 request/6 đơn; continuous có nhịp và cap; đối chiếu invariant DB. Các số này là lịch sử evidence ngày 01/12/2026, chỉ đưa vào bản cuối sau đối chiếu file gốc.
6. Benchmark k6: 50/100 VU theo cấu hình đã đo, latency/RPS/error và điều kiện host chung; không gọi là năng lực chịu tải tối đa hoặc suy ra cho triển khai public.
7. Backup/restore và phục hồi; hạn chế: backlog outbox, notification có thể trễ, thiếu dữ liệu monitor không phải 0, phụ thuộc auth khi DB/Redis lỗi.
8. Đánh giá mức đáp ứng mục tiêu, vấn đề còn lại và phạm vi chưa kiểm chứng.

### Phần cuối

- Kết luận: kết quả bám từng mục tiêu, đóng góp của đề tài, hạn chế và hướng phát triển vừa sức đồ án.
- Tài liệu tham khảo có đánh số, trích dẫn trong nội dung, ưu tiên tài liệu chính thức; kiểm tra URL/ngày truy cập khi biên soạn. Không lấy danh sách AI/NLP của PDF cho đề tài Daisy.
- Phụ lục A: các bước cài đặt và demo không có code; phụ lục B: test case bổ sung/bảng dữ liệu cần thiết; phụ lục C: liên kết repository và nguồn dữ liệu/giấy phép. Không đính kèm toàn bộ schema, API payload hoặc mã nguồn.

## 5. Kế hoạch theo các phase lớn

Các phase là thứ tự thực hiện và bàn giao, không phải lịch trình. Lượt hiện tại chỉ tạo file kế hoạch này; các đầu ra trong bảng là việc của lượt biên soạn sau.

| Phase | Công việc | Đầu ra dự kiến | Điều kiện hoàn thành |
| --- | --- | --- | --- |
| BC-01 — Chốt đề cương và nguồn | Xác minh metadata bìa/quy định trường; chốt tên đề tài; ghi revision; đối chiếu chức năng, migration và contract; lập bảng yêu cầu–chương–evidence; phân loại dữ liệu thiếu | `baocao/noi-dung/de-cuong.md`, `baocao/noi-dung/ma-tran-nguon.md` | Không còn công nghệ sai hoặc chức năng tương lai được viết thành đã có; mục thiếu được liệt kê rõ |
| BC-02 — Soạn nội dung | Viết mở đầu và 5 chương/phần cuối theo đề cương; chuẩn hóa thuật ngữ; mô tả nghiệp vụ/cơ chế; lập bảng kết quả có nguồn và giới hạn | Các bản thảo chương trong `baocao/noi-dung/`; danh sách tài liệu tham khảo | Mỗi nhận định kết quả có evidence, không có mã nguồn/secret hoặc số liệu tự đặt |
| BC-03 — Chuẩn bị hình và minh chứng | Vẽ kiến trúc/use case/ERD/sequence/state machine; chọn ảnh giao diện; chụp bổ sung bằng dữ liệu test nếu thiếu, không sửa chức năng; lập caption và ghi công ảnh | `baocao/tai-nguyen/so-do/`, `baocao/tai-nguyen/anh-giao-dien/`, `baocao/noi-dung/danh-muc-minh-hoa.md` | Hình rõ khi in A4, đúng hệ thống, không chứa code/PII; mỗi hình có mục đích và vị trí trong chương |
| BC-04 — Dàn trang DOCX | Tạo style Word; ghép nội dung/hình/bảng; section/page numbering; tạo TOC/danh mục/cross-reference; căn chỉnh theo mẫu được chốt | `baocao/dau-ra/bao-cao-do-an-ecom.docx` | Nội dung chỉnh sửa được, heading/caption/field có cấu trúc, tham chiếu và phân trang nhất quán |
| BC-05 — Rà soát và bàn giao | Kiểm chéo mã nguồn/evidence; đọc ngôn ngữ; cập nhật fields; render toàn bộ; kiểm từng trang; sửa tràn/cắt bảng/chữ lỗi; kiểm lại mọi trang sau lần sửa cuối | DOCX cuối; PDF kiểm tra bố cục; `baocao/dau-ra/bien-ban-kiem-tra.md` | Đạt checklist mục 9; ghi rõ thông tin còn thiếu nếu chưa thể chốt bản nộp |

Phụ thuộc: BC-01 → BC-02; BC-03 bám đề cương đã chốt và bổ sung theo bản thảo; BC-04 chỉ ghép khi nội dung/hình đã đủ; BC-05 kiểm lại bản DOCX sau cùng. PDF render là bản QA phụ trợ, DOCX là sản phẩm chính.

## 6. Danh mục minh họa cần chuẩn bị

| Nhóm | Nội dung | Nguồn/việc cần làm |
| --- | --- | --- |
| Bài toán và quyền | Use case Guest/Customer/Admin; ma trận quyền | Requirements, route/middleware hiện tại |
| Kiến trúc | Kiến trúc logic; Docker deployment; luồng monitor | Kiến trúc, Compose, monitoring và mã nguồn; vẽ lại thay vì chụp cấu hình |
| Dữ liệu | ERD tổng quan và các nhóm identity/catalog/order/event; bảng thực thể chính | Migration đầy đủ hiện tại, không chỉ ERD phase đầu |
| Nghiệp vụ | Sequence checkout, mock retry/hủy; state machine; outbox→worker→notification | State machine, services, event contract; sơ đồ hướng dọc, chia nhỏ nếu khó đọc |
| Customer | Catalog/detail/cart/checkout/order/notification/review; ảnh responsive đại diện | `docs/evidence/frontend-polish/`, `docs/evidence/phase-06/`; chọn ảnh đúng phiên bản hoặc chụp lại |
| Admin | Quản lý kho/đơn/coupon/review và dashboard | Ảnh evidence hiện có; kiểm lại tính đầy đủ trước khi dùng |
| Monitor | Tổng quan và biểu đồ; trạng thái thiếu nguồn nếu cần minh họa | `docs/evidence/monitoring/`, `docs/evidence/simulator/monitor-with-simulation.png` |
| Đánh giá | Bảng test; biểu đồ benchmark có đơn vị; bảng invariant simulator | Raw JSON/log gốc và báo cáo tương ứng; không dùng ảnh log/terminal |

Mỗi ảnh phải có chú thích giải thích người dùng đang làm gì và kết quả chứng minh điều gì. Dùng dữ liệu demo/test, ẩn email/địa chỉ nếu không cần; không hiển thị token, cookie, password, DSN, khóa API hoặc private fixture. Không chỉnh sửa biểu đồ/số liệu để làm đẹp kết quả. Nếu dùng ảnh sản phẩm ABO phải giữ ghi công và liên kết giấy phép phù hợp.

## 7. Quy cách DOCX dự kiến

Đây là thiết lập đề xuất theo hình thức mẫu, **không khẳng định là quy định chính thức của trường**. Quy định/mẫu Word chính thức nếu có sẽ được ưu tiên khi biên soạn.

- A4 dọc; phông Times New Roman; cỡ thân bài đề xuất 13 pt, giãn dòng 1,5; lề đề xuất trái 3 cm, phải 2 cm, trên/dưới 2,5 cm. Kiểm lại bảng/hình ở kích thước in thực tế.
- Bìa theo tinh thần mẫu: tên trường/khoa, logo đúng nguồn, tên đề tài và bảng thông tin; không kéo nguyên ảnh bìa cũ vào Word. Không sao chép ngày nộp hoặc logo khi chưa xác minh đơn vị.
- Dùng Heading 1–3, numbering nhất quán và ngắt trang chương; không dùng dấu cách/tab thủ công để căn mục lục hoặc giả heading.
- Bìa không hiện số trang; phần đầu và thân bài dùng section riêng, thân bài bắt đầu từ 1. Cách đánh số phần đầu theo quy định trường; nếu chưa có, đề xuất số La Mã.
- Bảng/hình có caption theo chương và tham chiếu tự động; danh mục lấy từ caption. Giữ heading với đoạn sau, lặp header bảng dài, tránh tách hàng và caption khỏi hình.
- Sơ đồ hướng dọc, xuất dạng vector khi công cụ hỗ trợ hoặc ảnh đủ nét; ERD lớn chia nhóm, không thu nhỏ đến mức không đọc được.
- Khi hoàn thiện phải cập nhật TOC, danh mục, cross-reference và page fields bằng công cụ Word/LibreOffice hỗ trợ; không chỉ chèn field rồi coi là đã đúng.
- Render DOCX sang PDF/ảnh và kiểm toàn bộ trang theo quy trình skill Documents, gồm bìa, mục lục, bảng nhiều trang, sơ đồ và phụ lục. Kiểm lại chữ tiếng Việt, font fallback và bố cục sau cập nhật fields.

## 8. Thông tin cần chốt trước bản nộp

Không suy thông tin bìa của người dùng từ PDF. Các mục sau chưa được xác nhận trong yêu cầu hiện tại, không cản trở việc lập plan:

1. Tên đề tài chính thức, trường/khoa và loại báo cáo (đồ án môn học hay tốt nghiệp).
2. Họ tên, mã sinh viên, lớp, khóa, ngành/chuyên ngành; tên/học vị giảng viên và địa điểm/ngày nộp.
3. Quy định trình bày của trường, mẫu bìa/logo được phép dùng; yêu cầu lời cam đoan, nhận xét và chuẩn trích dẫn nếu có.
4. Revision cuối dùng viết báo cáo; có cần chạy/chụp lại demo để phản ánh bản đó hay dùng evidence lịch sử đã ghi rõ ngày.

Khi viết bản thảo có thể đánh dấu mục thiếu trong hồ sơ nguồn; trước bản nộp phải điền bằng thông tin đã xác nhận. Không tự tạo tên người, chữ ký, số liệu hay xác nhận của trường. Hướng phát triển tương lai phải tách rõ khỏi kết quả đã triển khai.

## 9. Checklist nghiệm thu báo cáo sau này

- [ ] Đúng đề tài Daisy, đúng Go/Gin và React; không còn nội dung Daisy/AI/NLP/Fiber/Svelte hoặc ảnh dự án mẫu bị sót.
- [ ] Có đầy đủ mở đầu, yêu cầu, thiết kế, kết quả giao diện, kiểm thử, đánh giá, kết luận và tham khảo.
- [ ] Không có code block, listing, ảnh IDE/mã nguồn, SQL/config/JSON/curl hay phụ lục chứa code; hướng dẫn thao tác được trình bày bằng văn xuôi/bảng.
- [ ] ERD/API/trạng thái đơn hàng khớp bản triển khai; mô tả quyền và lỗi có kiểm chứng; số lượng bảng/route chỉ dùng khi đã đếm lại và cần thiết.
- [ ] Monitor là Viewer + WAS + Prometheus, không nhầm Grafana; pprof tùy chọn và khác metrics; `null`/mất nguồn không bị ghi thành 0.
- [ ] COD/mock/dữ liệu demo được phân biệt với tiền thật; không viết refund, nhiều kho/nhiều người bán hoặc triển khai public như chức năng đã có.
- [ ] Mỗi số liệu test/benchmark/simulator có nguồn, ngày/môi trường và giới hạn; không tự ghi coverage, SLO hoặc chịu tải tối đa.
- [ ] Nguồn ảnh/dữ liệu được ghi công; không có thông tin cá nhân không cần thiết hoặc secret, kể cả thông tin từ PDF tham khảo.
- [ ] Metadata bìa và ngày tháng đã chốt; caption/danh mục/trích dẫn thống nhất, không còn nội dung đánh dấu chưa điền trong bản nộp.
- [ ] DOCX chỉnh sửa được; field đã cập nhật; mọi trang render cuối đã kiểm, không tràn/cắt chữ/bảng, hình mờ hoặc lỗi dấu tiếng Việt.

## 10. Kết quả lượt lập kế hoạch

Đã đọc nội dung PDF, kiểm tra trực quan các trang đại diện bìa/mã nguồn/kiểm thử, đối chiếu manifest công nghệ, cấu trúc hệ thống và tài liệu/evidence hiện có. Chỉ tạo kế hoạch này; giữ nguyên PDF mẫu, chưa tạo DOCX/PDF báo cáo mới, chưa chạy lại hệ thống hoặc thay đổi mã nguồn.


## 11. Kết quả biên soạn — 07/12/2026

Đã triển khai BC-01 đến BC-05 trên revision dự án `7e0edc6`. Bộ bàn giao gồm [DOCX](../baocao/dau-ra/bao-cao-do-an-daisy.docx), [PDF đối chiếu bố cục](../baocao/dau-ra/bao-cao-do-an-daisy.pdf), [nội dung nguồn](../baocao/noi-dung/) và [tài nguyên](../baocao/tai-nguyen/). Đã kiểm 22 trang A4, mục lục, danh mục 9 hình và 8 bảng đánh số. Theo yêu cầu, giữ mẫu bìa và để trống ô sinh viên, giảng viên cùng ngày nộp. Xem [biên bản kiểm tra](../baocao/dau-ra/bien-ban-kiem-tra.md).
