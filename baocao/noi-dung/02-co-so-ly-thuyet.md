# CHƯƠNG 2. CƠ SỞ LÝ THUYẾT VÀ CÔNG NGHỆ

Chương này giải thích vai trò của các công nghệ Daisy sử dụng và lý do chúng phù hợp với bài toán cửa hàng. Một lượt mua hàng là ví dụ xuyên suốt. Giao diện nhận lựa chọn của khách, API kiểm tra yêu cầu, cơ sở dữ liệu ghi giao dịch và dịch vụ nền xử lý thông báo sau khi đơn được tạo.

## 2.1. Kiến trúc ứng dụng web và hợp đồng API

### 2.1.1. Mô hình máy khách và máy chủ

Trong mô hình máy khách và máy chủ, trình duyệt thu nhận thao tác và hiển thị kết quả. Dịch vụ máy chủ thực hiện quy tắc nghiệp vụ và truy cập dữ liệu. Daisy triển khai giao diện bằng Viewer và dịch vụ máy chủ bằng WAS. Ví dụ, thao tác chọn sản phẩm diễn ra trong Viewer, còn WAS kiểm tra tồn kho và quyền truy cập khi nhận yêu cầu đặt hàng [1], [2].

Việc phân chia này giúp thay đổi bố cục, màu sắc hoặc cách hiển thị dữ liệu của cửa hàng mà vẫn giữ được một nơi thực thi các quy tắc về giá, kho và quyền. Cả trang khách và trang quản trị đọc dữ liệu theo cùng hợp đồng.

### 2.1.2. HTTP, JSON và OpenAPI

HTTP là giao thức trao đổi yêu cầu và phản hồi giữa Viewer và WAS. Daisy tổ chức API theo tài nguyên, chẳng hạn sản phẩm, giỏ hàng và đơn hàng. JSON được dùng để trao đổi cấu trúc dữ liệu. Mã trạng thái và nội dung lỗi giúp Viewer chọn cách hiển thị phù hợp khi yêu cầu thành công, thiếu quyền hoặc không đáp ứng điều kiện nghiệp vụ [2].

OpenAPI là đặc tả mô tả giao diện HTTP để người đọc và công cụ có thể hiểu đường dẫn, dữ liệu và phản hồi [9]. Daisy dùng đặc tả để phục vụ tài liệu Swagger UI và sinh kiểu TypeScript cho Viewer. Khi dữ liệu đơn thay đổi, hai phía có cùng nguồn đối chiếu. Việc kiểm tra quyền và dữ liệu đầu vào vẫn được thực hiện khi API nhận yêu cầu [1], [2].

@figure http-openapi.png Hình 2.1. Vai trò của Viewer, giao thức HTTP và WAS
---
## 2.2. Ngôn ngữ và thư viện phía máy chủ

### 2.2.1. Go

Go là ngôn ngữ biên dịch có kiểu tĩnh và thư viện chuẩn hỗ trợ HTTP, quản lý thời hạn xử lý và kiểm thử. Goroutine cho phép tổ chức các tác vụ đồng thời trong cùng tiến trình. Trong Daisy, Go được dùng cho WAS, worker, CLI và bộ giả lập. WAS xử lý API, còn worker đảm nhiệm các tác vụ nền liên quan đến sự kiện và thông báo [1], [2], [10].

@figure logo-go.png Hình 2.2. Biểu trưng chính thức của ngôn ngữ Go [26]

Chọn Go giúp các thành phần máy chủ dùng chung hệ kiểu, cách cấu hình và công cụ kiểm thử. API và worker có thể được đóng gói dưới dạng tệp thực thi và chạy riêng. Khi broker gián đoạn, việc theo dõi tiến trình worker tách biệt giúp khoanh vùng chỗ chậm mà vẫn xem được hoạt động của API.

### 2.2.2. Gin

Gin là framework HTTP cho Go, cung cấp định tuyến, nhóm đường dẫn và middleware [11]. Daisy sử dụng Gin để tách nhóm API công khai, nhóm cần đăng nhập và nhóm quản trị. Các bước như gắn mã yêu cầu hoặc kiểm tra quyền có thể được áp dụng theo tầng chung. Phần xử lý đơn và kho được tổ chức trong các mô-đun nghiệp vụ [2].

Lợi ích là cách nhận yêu cầu và xử lý lỗi thống nhất giữa nhiều chức năng. Khi bổ sung một thao tác quản trị, người phát triển có thể dùng lại cơ chế xác thực và phân quyền đã áp dụng cho các thao tác cùng nhóm.

### 2.2.3. GORM và trình điều khiển PostgreSQL

GORM hỗ trợ ánh xạ dữ liệu giữa cấu trúc Go và bảng quan hệ, đồng thời cung cấp cách thực thi nhiều thao tác trong cùng giao dịch [12]. Daisy dùng GORM cho truy cập dữ liệu và kết hợp câu lệnh SQL ở các điểm cần kiểm soát truy vấn hoặc khóa bản ghi. Lược đồ được quản lý bằng migration có phiên bản [1], [2].

Cách kết hợp này giúp các thao tác đọc và cập nhật thông thường nhất quán, đồng thời giữ rõ phạm vi giao dịch của checkout. Ràng buộc dữ liệu quan trọng được định nghĩa trong lược đồ PostgreSQL để bảo vệ dữ liệu cả khi có nhiều yêu cầu đồng thời.
---
## 2.3. Công nghệ giao diện người dùng

### 2.3.1. React

React là thư viện xây dựng giao diện bằng các thành phần có thể kết hợp và tái sử dụng. Trạng thái giúp giao diện cập nhật khi dữ liệu hoặc thao tác thay đổi [13]. Viewer Daisy dùng cách tổ chức này cho bộ lọc danh mục, thẻ sản phẩm, biểu mẫu, tiến trình đơn và thẻ chỉ số trong monitor [1].

Việc tách thành phần cho phép tái sử dụng trạng thái đang tải, lỗi và dữ liệu trống trên nhiều trang. Ví dụ, thẻ sản phẩm tập trung vào ảnh, tên, giá và tình trạng hàng, còn trang danh mục điều phối tìm kiếm và phân trang. Khi chỉnh bảng màu Daisy, các thành phần dùng chung có thể đổi đồng bộ.

### 2.3.2. TypeScript

TypeScript bổ sung hệ kiểu tĩnh cho JavaScript và hỗ trợ phát hiện nhiều trường hợp sử dụng dữ liệu sai trước khi chạy [14]. Daisy dùng TypeScript cho Viewer và sinh các kiểu dữ liệu từ hợp đồng OpenAPI. Các kiểu giúp phân biệt dữ liệu chi tiết đơn, thông tin sản phẩm và giá trị chỉ số có thể bị thiếu.

Khi trường dữ liệu hoặc kiểu trạng thái thay đổi, quá trình kiểm tra kiểu có thể chỉ ra các vị trí giao diện cần cập nhật. API vẫn kiểm tra dữ liệu do trình duyệt gửi vì kiểu tĩnh của Viewer chỉ áp dụng trong quá trình phát triển.

### 2.3.3. Vite và Tailwind CSS

Vite cung cấp máy chủ phát triển, cơ chế cập nhật mô-đun trong lúc sửa và quy trình tạo gói tài nguyên để triển khai [15]. Daisy dùng Vite để chạy Viewer và chuyển hướng yêu cầu API khi phát triển. Bản build sau đó được Nginx phục vụ trong Docker.

Tailwind CSS cung cấp các lớp tiện ích để mô tả bố cục, khoảng cách, chữ và cách hiển thị theo kích thước màn hình [16]. Daisy dùng các lớp này cho biểu mẫu và bố cục thông thường, kết hợp CSS dùng chung cho logo và bảng màu vàng, kem, nâu. Cách tổ chức giúp duy trì cùng nhận diện trên cửa hàng, quản trị và monitor trong khi từng màn hình vẫn có bố cục phù hợp với công việc.

@figure frontend-stack.png Hình 2.3. Vai trò của React, TypeScript, Vite và Tailwind CSS trong Viewer
---
## 2.4. PostgreSQL và tính nhất quán giao dịch

### 2.4.1. Cơ sở dữ liệu quan hệ

PostgreSQL lưu dữ liệu theo bảng, với khóa và ràng buộc để bảo toàn quan hệ giữa các bản ghi. Giao dịch giúp thực hiện một nhóm thay đổi theo nguyên tắc cùng thành công hoặc cùng hoàn tác [17]. Daisy dùng PostgreSQL làm nguồn dữ liệu nghiệp vụ cho tài khoản, catalog, tồn kho, đơn, thanh toán, coupon và thông báo [1], [2].

Dữ liệu đơn cần tham chiếu đúng tài khoản và hàng hóa. Giá ở thời điểm mua được ghi cùng chi tiết đơn để lịch sử vẫn đọc được khi giá sản phẩm thay đổi. Dữ liệu tiền được xử lý bằng số nguyên theo đơn vị đồng trong phạm vi đồ án, giúp phép cộng tổng tiền và giảm giá có kết quả nhất quán.

@figure postgresql-transaction.png Hình 2.4. Giao dịch checkout trên PostgreSQL. Biểu trưng PostgreSQL từ [27]

### 2.4.2. Giao dịch checkout và khóa dữ liệu

Một yêu cầu checkout có thể liên quan tới nhiều mặt hàng. WAS kiểm tra giỏ, địa chỉ, giá, coupon và số lượng. Khi hợp lệ, hệ thống ghi đơn và chi tiết, giữ kết quả thanh toán ban đầu, trừ kho, xóa giỏ và ghi sự kiện cần chuyển tiếp. Nếu một mặt hàng không còn đủ, các thay đổi trong giao dịch bị hoàn tác. Việc khóa các bản ghi nghiệp vụ cần cập nhật giúp kiểm soát trường hợp nhiều người mua cùng một sản phẩm [2], [4].

### 2.4.3. Tính lũy đẳng khi gửi lại

Nếu WAS đã ghi đơn mà kết nối bị ngắt trước khi Viewer nhận phản hồi, khách có thể bấm thử lại. Daisy dùng khóa lũy đẳng để nhận diện ý định đặt hàng. WAS đối chiếu khóa và dấu vết nội dung, sau đó trả kết quả đã lưu cho yêu cầu lặp phù hợp. Lợi ích là cùng một thao tác chỉ tạo một đơn và trừ kho một lần, kể cả khi khách chưa biết lần trước đã thành công hay chưa [2], [4].

Cơ chế này bổ sung cho giao dịch. Giao dịch giữ các thay đổi của một lần checkout nhất quán, còn lũy đẳng kiểm soát tác động của nhiều lần gửi cùng yêu cầu.
---
## 2.5. Redis, RabbitMQ và xử lý nền

### 2.5.1. Redis

Redis là kho dữ liệu dùng cấu trúc nhanh trong bộ nhớ, phù hợp lưu dữ liệu đọc lặp lại hoặc bộ đếm truy cập. Với cách đọc qua cache, ứng dụng thử lấy dữ liệu đã lưu và quay về nguồn gốc khi không tìm thấy kết quả [18]. Daisy dùng Redis cho catalog và giới hạn tần suất ở các điểm truy cập thích hợp [2], [4].

Khi nhiều khách xem cùng danh mục, cache giúp giảm số lần thực hiện truy vấn lặp. Thế hệ cache thay đổi theo cập nhật catalog hoặc kho để hạn chế dùng lại dữ liệu cũ. PostgreSQL vẫn là nguồn dữ liệu cho quyết định về giá, số lượng và giao dịch checkout.

### 2.5.2. RabbitMQ và transactional outbox

RabbitMQ là broker nhận, định tuyến và chuyển thông điệp. Hệ thống hỗ trợ xác nhận từ phía xuất bản và tiêu thụ để ứng dụng quản lý việc gửi, xử lý và giao lại thông điệp [19]. Daisy dùng worker và RabbitMQ để chuyển các sự kiện đã lưu thành tác vụ nền, như ghi thông báo cho người dùng [2].

Giải pháp transactional outbox ghi sự kiện cần chuyển tiếp cùng giao dịch tạo hoặc cập nhật đơn. Sau commit, worker đọc các sự kiện đang chờ và chuyển lên broker. Nếu broker chưa sẵn sàng, sự kiện còn trong cơ sở dữ liệu. Khi được giao lại, consumer kiểm tra dấu vết sự kiện trước khi ghi thông báo. Lỗi tạm thời có lượt thử lại hữu hạn. Thông điệp vượt giới hạn được đưa vào DLQ để kiểm tra riêng.

@figure redis-rabbitmq.png Hình 2.5. Phân vai Redis, PostgreSQL và RabbitMQ trong Daisy

@table Bảng 2.1. Vai trò của các thành phần lưu trữ và xử lý
| Thành phần | Dữ liệu hoặc công việc | Lợi ích trong Daisy |
| PostgreSQL | Đơn, tồn kho, thanh toán và outbox. | Ghi nhận nhất quán các thay đổi nghiệp vụ. |
| Redis | Kết quả đọc catalog và bộ đếm. | Giảm truy vấn lặp và kiểm soát tần suất truy cập. |
| RabbitMQ và worker | Chuyển và xử lý sự kiện sau giao dịch. | Tách việc ghi thông báo khỏi yêu cầu checkout. |
---
## 2.6. Xác thực, phân quyền và sở hữu

### 2.6.1. JWT truy cập và phiên làm mới

JWT là định dạng biểu diễn các thông tin xác nhận giữa các bên, có thể được ký để kiểm tra tính toàn vẹn [20]. Sau khi xác thực, Daisy cấp JWT truy cập có thời hạn. API kiểm tra token và trạng thái phiên trước khi cung cấp tài nguyên riêng. Người dùng tiếp tục phiên bằng cơ chế làm mới qua cookie. Viewer giữ token truy cập trong bộ nhớ [2], [4].

Việc phân tách thông tin truy cập ngắn hạn và phiên làm mới giúp giới hạn thời gian sử dụng của token truy cập, đồng thời duy trì trải nghiệm mua sắm khi người dùng chuyển trang. Cơ sở dữ liệu lưu trạng thái phiên để áp dụng thu hồi khi người dùng đăng xuất hoặc khi phiên không còn hợp lệ.

### 2.6.2. Vai trò và kiểm tra chủ sở hữu

Daisy phân quyền theo vai trò ở biên API. Người chưa đăng nhập có thể đọc thông tin công khai. Khách đã đăng nhập được dùng giỏ, đặt hàng, quản lý địa chỉ và thông báo của mình. Quản trị viên được truy cập các nghiệp vụ như điều chỉnh kho, xử lý đơn và xem monitor [2].

Vai trò và quyền sở hữu giải quyết hai câu hỏi khác nhau. Vai trò xác định nhóm thao tác được thực hiện. Quyền sở hữu xác định bản ghi cụ thể mà người dùng được thao tác. Chẳng hạn, hai khách có cùng vai trò vẫn cần được tách phạm vi khi xem đơn hàng. Kiểm tra tại WAS giúp giữ quy tắc này nhất quán trên cả giao diện lẫn các client khác [4].

@figure auth-layers.png Hình 2.6. Ba lớp kiểm tra quyền tại WAS

@table Bảng 2.2. Kiểm tra quyền theo lớp
| Lớp kiểm tra | Câu hỏi nghiệp vụ | Ví dụ tại Daisy |
| Xác thực | Phiên của người gửi còn hợp lệ không? | Khách đăng nhập trước khi đặt đơn. |
| Phân quyền | Vai trò này được thực hiện thao tác nào? | API monitor yêu cầu quyền quản trị. |
| Sở hữu tài nguyên | Bản ghi thuộc người dùng nào? | Khách chỉ đọc đơn, địa chỉ và thông báo của mình. |
---
## 2.7. Đóng gói, triển khai và cấu hình

### 2.7.1. Docker và Docker Compose

Docker đóng gói dịch vụ cùng các thành phần cần thiết để chạy. Docker Compose mô tả ứng dụng gồm nhiều container, với cấu hình các dịch vụ, mạng và vùng dữ liệu lưu bền [21]. Cấu hình Daisy điều phối Viewer, WAS, worker, PostgreSQL, Redis, RabbitMQ và Prometheus. Các bước chuẩn bị lược đồ và dữ liệu được tách khỏi tiến trình phục vụ API [1], [3].

Lợi ích của Compose trong đồ án là tái lập một môi trường cho cả phát triển, kiểm thử và trình diễn. Ví dụ, có thể chạy một bộ cơ sở dữ liệu thử riêng để tạo đơn mà vẫn giữ môi trường dùng hằng ngày. Việc định nghĩa vùng dữ liệu riêng cũng hỗ trợ kiểm tra dữ liệu khi khởi động lại dịch vụ.

### 2.7.2. Nginx

Nginx có thể phục vụ tài nguyên tĩnh và chuyển tiếp yêu cầu đến dịch vụ khác [22]. Trong Daisy, Nginx phục vụ gói Viewer và chuyển các yêu cầu API phù hợp tới WAS. Người dùng truy cập giao diện và API qua một địa chỉ trên trình duyệt, giúp cấu hình demo đơn giản và giữ rõ vai trò của từng tiến trình.

@figure docker-runtime.png Hình 2.7. Các nhóm thành phần chạy trong Docker Compose

### 2.7.3. Cobra, Viper và TOML

Cobra hỗ trợ tổ chức lệnh và nhóm tùy chọn cho ứng dụng dòng lệnh Go. Viper hỗ trợ đọc và hợp nhất nhiều nguồn cấu hình. TOML là định dạng văn bản giúp tổ chức giá trị cấu hình theo nhóm [23]. Daisy dùng các công cụ này để gom lệnh chạy API, worker, migration, seed và bộ giả lập [3].

Daisy ưu tiên cờ lệnh, sau đó đến biến môi trường, tệp TOML và mặc định. Nhờ đó cùng một ứng dụng có thể chạy với các cổng, dịch vụ phụ thuộc và mức đo khác nhau giữa môi trường local và kiểm thử. Cấu hình mẫu dùng giá trị minh họa. Thông tin kết nối và khóa phiên của từng môi trường được cung cấp riêng.
---
## 2.8. Quan sát hệ thống và kiểm thử tương tác

### 2.8.1. Prometheus và monitor Daisy

Prometheus lưu chỉ số theo chuỗi thời gian, kết hợp giá trị đo, dấu thời gian và nhãn [24]. API và worker của Daisy cung cấp các chỉ số để Prometheus thu thập. WAS đọc kết quả tổng hợp và Viewer trình bày trên trang monitor của quản trị viên [5].

Chỉ số lưu lượng giúp biết có bao nhiêu yêu cầu được xử lý trong một khoảng thời gian. Độ trễ p95 giúp đọc mức phản hồi mà phần lớn yêu cầu đạt được. Chỉ số cache và outbox hỗ trợ phân biệt tình huống API vẫn trả lời với tình huống tác vụ nền đang tích tụ. Dashboard hiển thị dữ liệu thiếu bằng khoảng trống hoặc dấu gạch để người đọc phân biệt với giá trị đo bằng 0.

@figure monitor-pipeline.png Hình 2.8. Luồng chỉ số từ API và worker đến monitor Daisy

### 2.8.2. Go pprof

pprof dùng dữ liệu profiling để phân tích CPU, bộ nhớ và các đặc điểm thực thi của chương trình Go [25]. Daisy cho phép mở profiling local theo nhu cầu. Các chỉ số Prometheus hỗ trợ nhận biết thời điểm có dấu hiệu bất thường. Hồ sơ pprof có thể hỗ trợ tìm phần công việc tiêu tốn tài nguyên trong một lần tái hiện. Vì vậy hai cơ chế phục vụ hai mức quan sát khác nhau [5].

### 2.8.3. Bộ giả lập tương tác

Bộ giả lập của Daisy thực hiện các thao tác nghiệp vụ qua API trên dữ liệu thử riêng. Smoke chạy các kịch bản có điều kiện đạt rõ ràng. Continuous lặp các thao tác có nhịp để quan sát hệ thống và áp dụng giới hạn lượt tạo đơn. Nếu một kịch bản gửi lại checkout, báo cáo có thể đối chiếu số đơn tạo ra, thay đổi tồn kho và phản hồi API [6].

@table Bảng 2.3. Phân biệt các công cụ quan sát
| Công cụ | Câu hỏi cần trả lời |
| Prometheus và monitor | Lưu lượng, lỗi, độ trễ và tác vụ nền thay đổi thế nào? |
| pprof | Tài nguyên được sử dụng ở phần thực thi nào khi tái hiện vấn đề? |
| Smoke và continuous | Kịch bản nghiệp vụ có đúng mong đợi và tạo hoạt động gì trên hệ thống thử? |
