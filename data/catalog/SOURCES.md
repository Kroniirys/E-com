# Nguồn dữ liệu nội thất và đồ gia dụng

Đối chiếu nguồn chính thức ngày 30/11/2026. Đây là bộ dữ liệu demo cho đồ án cá nhân.

| Nguồn | Nội dung phù hợp | Điều kiện và giới hạn | Quyết định |
| --- | --- | --- | --- |
| [Amazon Berkeley Objects](https://amazon-berkeley-objects.s3.amazonaws.com/index.html) | Listing đa ngôn ngữ, ảnh đúng sản phẩm, thương hiệu, vật liệu, màu, kích thước; nhiều nội thất/đèn/quạt | Trang tải và [giấy phép hiện tại](https://amazon-berkeley-objects.s3.amazonaws.com/LICENSE-CC-BY-4.0.txt) ghi CC BY 4.0, cần ghi công và chỉ rõ thay đổi. Không có giá bán hiện hành/tồn kho | Dùng chính; tải tập con và ảnh local |
| [DummyJSON Products](https://dummyjson.com/docs/products) | API mẫu có tên, giá, stock, ảnh, furniture/home-decoration/kitchen-accessories | [Repo dùng MIT](https://github.com/Ovi/DummyJSON/blob/master/LICENSE) cho phần mềm và tài liệu. Chưa xác minh quyền từng ảnh bên thứ ba; giá/stock là mock | Nguồn tham khảo; không phân phối ảnh từ nguồn này |
| [Unsplash](https://unsplash.com/license) | Ảnh không gian sống, nội thất cho banner/lifestyle | Giấy phép riêng, không bán ảnh nguyên trạng hoặc tái tạo dịch vụ cạnh tranh. Không phải DB SKU hay thông số sản phẩm | Tham khảo cho banner; không gắn ảnh phòng bất kỳ vào SKU |

ABO có cả quạt và nhiều đồ nội thất. Tập con này không bao gồm máy lạnh/tủ lạnh/máy giặt: nhóm `MAJOR_HOME_APPLIANCES` của shard được khảo sát thực tế là phụ kiện lọc nước tủ lạnh, vì vậy không trình bày chúng thành thiết bị nguyên chiếc. Không thu thập toàn bộ archive ảnh dung lượng lớn.

Một số bài giới thiệu ABO cũ ghi CC BY-NC; bộ này lưu giấy phép **CC BY 4.0 hiện tại ngay trên máy chủ phân phối**, không suy giấy phép ảnh từ license của mã nguồn. Không scrape các cửa hàng thương mại có điều kiện phân phối lại ảnh chưa rõ.
