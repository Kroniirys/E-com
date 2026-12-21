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

**Ví dụ về thay đổi hợp đồng dữ liệu**

Giả sử máy chủ bổ sung một cách sắp xếp mới. Người phát triển cần cập nhật mô tả trong OpenAPI, tạo lại kiểu TypeScript rồi kiểm tra nơi giao diện đọc và ghi tham số sort. Nếu chỉ thêm lựa chọn vào danh sách thả xuống, hàm đọc URL có thể loại giá trị mới và âm thầm đưa khách về thứ tự mặc định khi tải lại.

Daisy dùng openapi-typescript để tạo api.generated.ts từ hợp đồng của WAS. Kiểu sinh tự động giúp kiểm tra mã gọi API. Việc một lựa chọn có được giữ lại khi chuyển trang hay không vẫn cần một ca kiểm thử tương tác.

### 2.3.3. Vite và Tailwind CSS

Vite cung cấp máy chủ phát triển, cơ chế cập nhật mô-đun trong lúc sửa và quy trình tạo gói tài nguyên để triển khai [15]. Daisy dùng Vite để chạy Viewer và chuyển hướng yêu cầu API khi phát triển. Bản build sau đó được Nginx phục vụ trong Docker.

Tailwind CSS cung cấp các lớp tiện ích để mô tả bố cục, khoảng cách, chữ và cách hiển thị theo kích thước màn hình [16]. Daisy dùng các lớp này cho biểu mẫu và bố cục thông thường, kết hợp CSS dùng chung cho logo và bảng màu vàng, kem, nâu. Cách tổ chức giúp duy trì cùng nhận diện trên cửa hàng, quản trị và monitor trong khi từng màn hình vẫn có bố cục phù hợp với công việc.

@figure frontend-stack.png Hình 2.3. Vai trò của React, TypeScript, Vite và Tailwind CSS trong Viewer
**Từ mã nguồn đến trang được phục vụ**

Trong viewer/package.json, bước chuẩn bị tạo lại kiểu API và tập hợp tài liệu, dữ liệu danh mục. Sau đó trình biên dịch TypeScript kiểm tra dự án trước khi Vite đóng gói tài nguyên vào thư mục dist. Tách hai bước giúp phân biệt lỗi kiểu dữ liệu với lỗi đóng gói ảnh hoặc mô-đun.

Dockerfile của Viewer dùng Node.js để dựng giao diện. Ở giai đoạn tiếp theo, Nginx nhận thư mục dist và cấu hình phục vụ web. Khi một ảnh có ở máy phát triển nhưng bị thiếu trong môi trường Docker, cần kiểm tra ảnh đầu vào, bước chuẩn bị danh mục và đường dẫn tệp trong bản đóng gói.

> Kiểm tra giao diện • Dùng cùng một sản phẩm trên máy tính và điện thoại. Quan sát tên dài, mức giá và nút thêm vào giỏ. Một trang không tràn ngang vẫn có thể có nút bị che hoặc tên bị cắt quá sớm.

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

**Vòng đời của phiên trong Daisy**

Khi cần làm mới phiên, Viewer gọi POST /api/v1/auth/refresh. Sau khi có mã truy cập mới, Viewer dùng mã này để gọi GET /api/v1/auth/me và lấy thông tin người dùng hiện hành. Nếu nhiều thành phần cùng yêu cầu làm mới, chúng dùng chung tác vụ đang chạy trong bộ quản lý phiên.

Máy chủ lưu quan hệ giữa mã làm mới và phiên đăng nhập. Khi cấp mã kế tiếp, dịch vụ ghi thời điểm sử dụng mã cũ và liên kết tới mã thay thế. Khi xác thực yêu cầu, máy chủ kiểm tra tài khoản, phiên bản phiên, thời hạn và tình trạng thu hồi trong cơ sở dữ liệu.

**Tình huống đăng xuất trong lúc chờ phản hồi**

Giả sử khách chọn đăng xuất ngay khi yêu cầu làm mới đang trên đường về. Nếu giao diện chấp nhận vô điều kiện phản hồi cũ, tên tài khoản có thể xuất hiện trở lại. Trong session-runtime.ts, Viewer ghi nhận phiên bản trạng thái trước khi gửi và so sánh lại trước khi cập nhật người dùng. Kết quả đến muộn bị bỏ qua khi trạng thái đã chuyển sang phiên khác.

> Phân loại lỗi • Khi thao tác làm mới trả về HTTP 401, Viewer xóa trạng thái đăng nhập của phiên tương ứng. Lỗi đường truyền được chuyển cho lớp gọi xử lý vì chưa có đủ thông tin để kết luận phiên đã bị thu hồi.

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

---

## 2.9. Vận dụng công nghệ trong Daisy

### 2.9.1. Từ bộ lọc trên giao diện đến truy vấn sản phẩm

Một khách hàng tìm ghế phòng khách, chỉ muốn xem hàng còn trong kho và sắp xếp theo giá tăng dần. Khi mở một sản phẩm rồi quay lại, khách cần thấy đúng danh sách vừa xem. Bài toán này liên quan đến cả cách trình duyệt giữ trạng thái và cách máy chủ hiểu yêu cầu.

**React và trạng thái của màn hình**

Trong React, giao diện được dựng từ dữ liệu hiện tại. Nếu điều kiện tìm kiếm chỉ nằm trong bộ nhớ của thành phần, việc tải lại trang có thể làm mất lựa chọn. Daisy biểu diễn các tiêu chí tra cứu trên URL. Người nhận liên kết có thể mở lại cùng điều kiện, dù số lượng hàng tại thời điểm xem có thể đã thay đổi [13].

**TypeScript và dữ liệu đến từ bên ngoài**

Kiểu CatalogFilters quy định từ khóa, danh mục, cách sắp xếp và số trang. Các tiêu chí về phòng, giá, điểm đánh giá và tồn kho là tùy chọn. Kiểu dữ liệu giúp phát hiện lỗi khi viết chương trình. Khi chạy, người dùng vẫn có thể tự sửa URL nên hàm đọc bộ lọc phải kiểm tra từng giá trị [14].

Ví dụ, với page=0, rating=7 và sort=price_asc, Daisy đưa số trang về 1, bỏ mức điểm ngoài khoảng 1–5 và giữ thứ tự giá tăng dần. Từ khóa được bỏ khoảng trắng ở hai đầu và giới hạn ở 200 ký tự. Cách xử lý từng trường giữ lại các lựa chọn hợp lệ của khách.

**Từ tham số đến kết quả**

Máy chủ ánh xạ tiêu chí sắp xếp sang biểu thức truy vấn đã định sẵn. Với giá tăng dần, các sản phẩm bằng giá được xếp tiếp theo mã định danh. Thứ tự phụ giúp hai lần đọc trên cùng tập dữ liệu có ranh giới trang nhất quán. Khi giá hoặc tồn kho đổi giữa hai lần đọc, thành phần của trang vẫn có thể thay đổi.

> Thực hành • Sao chép liên kết sau khi lọc, mở ở thẻ mới và so sánh các tiêu chí. Sau đó sửa số trang thành 0. Đối chiếu cách khôi phục bộ lọc trong viewer/src/catalog-filters.ts và các ca thử tương ứng.

---

### 2.9.2. Go, Gin và hợp đồng giữa giao diện với máy chủ

Một lần bấm nút đặt hàng có thể tạo ra nhiều yêu cầu HTTP nếu đường truyền chập chờn. Để phân biệt lần gửi lại với một lần mua mới, trình duyệt và máy chủ phải thống nhất cách nhận diện thao tác, dữ liệu đầu vào và cách phản hồi khi có xung đột.

**Phân chia trách nhiệm**

Gin tiếp nhận yêu cầu HTTP và định tuyến đến hàm xử lý. Sau bước kiểm tra quyền và đọc dữ liệu, hàm xử lý chuyển thông tin cần thiết cho dịch vụ Go. Dịch vụ đặt hàng phối hợp giỏ, kho, ưu đãi và thanh toán. Việc tách lớp cho phép kiểm tra quy tắc đặt hàng ở mức dịch vụ và kiểm tra đường dẫn, phương thức, mã trả về ở mức HTTP [10], [11].

**Hợp đồng OpenAPI**

Tài liệu OpenAPI mô tả đầu vào và phản hồi theo từng thao tác. Daisy lưu hợp đồng ở was/api/openapi.yaml và sử dụng kiểu dữ liệu phía giao diện trong api.generated.ts. Việc đối chiếu các tuyến đã đăng ký với hợp đồng giúp phát hiện chênh lệch khi một bên thay đổi đường dẫn [9].

Khi xác nhận đơn, khách gửi địa chỉ, phiên bản giỏ, phương thức thanh toán và mã băm báo giá. Phiên bản trả lời câu hỏi giỏ đã thay đổi chưa. Mã băm cho biết báo giá khách vừa chấp nhận có còn phù hợp với dữ liệu máy chủ tính lại hay không.

**Giữ nguyên ý định khi mất phản hồi**

Trong intent.ts, giao diện ghi khóa thao tác cùng phương thức, đường dẫn và nội dung vào sessionStorage theo người dùng và nghiệp vụ. Nếu phản hồi bị mất, lần thử lại cùng nội dung có thể dùng khóa cũ. Khi nội dung khác với thao tác còn treo, giao diện phát hiện xung đột trước khi gửi.

> Giới hạn • Đóng thẻ có thể làm mất trạng thái cục bộ. Khi chưa rõ đơn đã tạo hay chưa, cần kiểm tra lịch sử đơn. Cơ chế lưu khóa phía máy chủ chỉ nhận biết lần thử lại khi bên gửi còn dùng đúng khóa.

---

### 2.9.3. GORM và PostgreSQL trong giao dịch đồng thời

Giả sử kho chỉ còn một chiếc ghế. Hai khách cùng nhìn thấy số lượng 1 rồi cùng xác nhận mua. Mỗi màn hình đều có thể hiển thị thông tin đúng tại lúc xem. Yêu cầu đặt ra cho cơ sở dữ liệu là chỉ cho phép một giao dịch lấy chiếc ghế cuối cùng.

**Phạm vi giao dịch**

GORM cung cấp đối tượng giao dịch để các hàm nghiệp vụ cùng dùng một phiên làm việc với PostgreSQL [12], [17]. Trong Daisy, thao tác ghi đơn, ghi chi tiết, thay đổi kho, dùng mã và tạo thanh toán phải cùng thành công. Nếu việc tạo thanh toán thất bại, các bước ghi trước đó trong giao dịch cũng bị hoàn tác.

**Khóa hàng và thứ tự truy cập**

Dịch vụ đặt hàng lấy khóa cập nhật trên các bản ghi sản phẩm theo thứ tự mã định danh rồi tải lại giỏ. Khi hai giỏ cùng chứa A và B theo thứ tự ngược nhau, quy ước lấy khóa theo mã làm giảm nguy cơ mỗi giao dịch giữ một sản phẩm rồi chờ sản phẩm còn lại. Thời gian giữ khóa vẫn tăng khi một giỏ có nhiều dòng.

Với chiếc ghế cuối cùng, giao dịch đến sau phải kiểm tra lại dữ liệu sau khi được cấp khóa. Nếu giao dịch trước đã trừ kho, bên đến sau không còn đủ hàng. Nếu giao dịch trước bị hoàn tác, lượt sau vẫn có thể tiếp tục khi các điều kiện khác hợp lệ.

**Ba lớp kiểm tra kết quả**

Cột số lượng cho biết trạng thái hiện tại. Nhật ký biến động giải thích vì sao số lượng thay đổi. Khóa duy nhất theo người thao tác, nghiệp vụ và khóa yêu cầu giúp phân biệt gửi lại với mua mới. Hai khách khác nhau có hai khóa độc lập, nên vẫn cần kiểm tra tồn kho dù đã có cơ chế chống gửi lặp.

> Kịch bản kiểm chứng đề xuất • Dùng hai tài khoản mua cùng một sản phẩm còn một chiếc. Đối chiếu số đơn thành công, số lượng cuối và tổng biến động kho. Kết quả mong đợi là một đơn, tồn bằng 0 và biến động ròng bằng −1.

---

### 2.9.4. Redis và chiến lược đọc danh mục theo phiên bản

Danh sách sản phẩm được nhiều khách truy cập nhưng có thể tốn chi phí tính toán do phải kết hợp giá, tồn kho, đánh giá và phân trang. Daisy lưu kết quả đọc công khai trong Redis theo mô hình cache-aside. Ứng dụng chủ động tìm dữ liệu trong bộ nhớ đệm và tự nạp lại khi cần [18].

**Tạo khóa cho một lần đọc**

Khi bật bộ nhớ đệm, dịch vụ đọc phiên bản hiện tại trong catalog_generation. Khóa Redis kết hợp phiên bản với dấu vết của truy vấn. Hai yêu cầu khác nhau về danh mục hoặc số trang có thể cùng dùng một phiên bản nhưng phải có khóa khác nhau. Danh sách sản phẩm được lưu 30 giây, chi tiết sản phẩm 60 giây. Truy vấn quản trị đi thẳng đến dữ liệu gốc.

**Vì sao cần cả phiên bản và thời hạn?**

Giả sử một trang chi tiết được lưu ở phiên bản 12. Khi một đánh giá mới được ghi và giao dịch hoàn tất, cơ chế kích hoạt trong PostgreSQL tăng phiên bản. Một lượt đọc mới thấy phiên bản 13 sẽ tìm theo khóa mới dù khóa cũ còn hạn. Thời hạn giúp dọn các kết quả cũ và giới hạn thời gian lưu khi dữ liệu phụ thuộc thay đổi mà phiên bản chưa tăng.

Daisy đọc phiên bản và nạp dữ liệu khi thiếu bộ đệm trong cùng giao dịch chỉ đọc ở mức Repeatable Read. Hai phép đọc cùng nhìn thấy một ảnh chụp dữ liệu. Vì vẫn cần đọc phiên bản, ngay cả một lần tìm thấy dữ liệu trong Redis cũng cần kết nối PostgreSQL.

**Khi Redis phản hồi chậm**

Mỗi thao tác đọc hoặc ghi Redis ở luồng này có giới hạn 100 mili giây. Khi phải tải lại từ cơ sở dữ liệu, mỗi đối tượng bộ đệm cho phép tối đa 16 lượt nạp đồng thời. Khi hết chỗ, dịch vụ có thể phản hồi HTTP 503 để hạn chế tải dồn lên cơ sở dữ liệu.

> Đối chiếu • Xem hàm Read trong was/internal/platform/cache/cache.go và hai hàm Product, Products của mô-đun catalog. Thời hạn bộ đệm không phải cam kết giữ giá. Daisy tính lại báo giá lúc đặt hàng.

---

### 2.9.5. RabbitMQ và Prometheus trong vận hành

Khách đã thấy mã đơn nhưng chưa nhận được thông báo. Để xác định nơi xảy ra chậm trễ, cần tách thời điểm ghi đơn, thời điểm chuyển sự kiện và thời điểm ghi thông báo. Mỗi mốc có một dấu vết riêng để kiểm tra.

**Bàn giao sự kiện qua RabbitMQ**

Daisy ghi một bản ghi outbox cùng giao dịch tạo đơn. Worker chọn sự kiện đủ điều kiện, bỏ qua dòng đang bị khóa và nhận quyền xử lý trong 10 giây. Mã nhận việc giúp ngăn một worker cũ đánh dấu hoàn tất sau khi quyền xử lý đã chuyển cho lượt khác.

Nếu phát hành thất bại, worker đặt lại thời điểm thử theo số lượt đã thực hiện, với khoảng chờ tối đa 30 giây. Nếu sự kiện đã được gửi nhưng tiến trình dừng trước khi đánh dấu, bản tin có thể xuất hiện lần nữa. Bên nhận dùng cặp tên bộ xử lý và mã sự kiện để nhận biết công việc đã làm [19].

**Đọc chỉ số Prometheus**

Monitor của Daisy tính tốc độ yêu cầu và tỷ lệ phản hồi lỗi 5xx trên cửa sổ 5 phút. Truy vấn loại chính đường dẫn monitor để việc tải lại màn hình ít làm sai lệch số liệu. Độ trễ trung bình được tính từ tổng thời gian và số lần xử lý. Phân vị p95 ước lượng từ các nhóm thời gian của biểu đồ tần suất [24].

Giả sử có 100 lần đọc bộ đệm, gồm 80 lần tìm thấy, 15 lần thiếu và 5 lần phải dùng nguồn thay thế do lỗi. Tỷ lệ tìm thấy là 80%. Hai nhóm còn lại cùng gây tải bổ sung cho cơ sở dữ liệu, nhưng cách xử lý khác nhau. Cần kiểm tra điều kiện truy vấn ở nhóm đầu và kết nối Redis ở nhóm sau.

> Chẩn đoán • Khi số sự kiện chờ và tuổi của sự kiện cũ nhất cùng tăng, kiểm tra worker và broker. Khi hàng chờ đã hết nhưng khách chưa thấy thông báo, kiểm tra tiếp bước tiêu thụ và chủ sở hữu thông báo. Các con số trong ví dụ là giả định.
