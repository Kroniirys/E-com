# Ghi công dữ liệu sản phẩm demo

Ảnh và metadata sản phẩm: **Amazon.com**, từ **Amazon Berkeley Objects (ABO) Dataset**.

- Nguồn: https://amazon-berkeley-objects.s3.amazonaws.com/index.html
- Giấy phép hiện tại của bộ dữ liệu: **Creative Commons Attribution 4.0 International (CC BY 4.0)**, https://creativecommons.org/licenses/by/4.0/ . Bản đầy đủ trong `licenses/ABO-CC-BY-4.0.txt` (trên website: `LICENSE.txt`).
- Nhóm xây dựng dataset/archive/benchmark theo mục Attribution của nguồn: Matthieu Guillaumin, Thomas Dideriksen, Kenan Deng, Himanshu Arora, Arnab Dhua, Xi (Brian) Zhang, Tomas Yago-Vicente (Amazon.com); Jasmine Collins, Shubham Goel, Jitendra Malik (UC Berkeley).
- Công trình: *ABO: Dataset and Benchmarks for Real-World 3D Object Understanding*, Jasmine Collins, Shubham Goel, Kenan Deng, Achleshwar Luthra, Leon Xu, Erhan Gundogdu, Xi Zhang, Tomas F. Yago Vicente, Thomas Dideriksen, Himanshu Arora, Matthieu Guillaumin, Jitendra Malik, CVPR 2022.
- Kiểm tra nguồn và thu thập tập con: 30/11/2026.

Thay đổi: chọn 154 listing `amazon.com` từ shard `listings_0.json.gz`, giữ bản ghi nguồn tại `raw/abo-selected.jsonl`; chọn tối đa hai ảnh/listing, đổi tên file theo hash của image ID, giữ nguyên byte ảnh gốc. Nhóm sản phẩm và mô tả được chuẩn hóa phục vụ đồ án; tên hiển thị gồm nhóm tiếng Việt, thương hiệu và mã rút gọn. Tên gốc được lưu trong mô tả. **Giá VND và tồn kho được tạo giả lập**, không phải giá hoặc khả năng cung ứng của Amazon. Không nhập đánh giá, tài khoản, đơn hàng hay cam kết bảo hành/giao hàng từ bên ngoài.

Manifest `normalized/products.json` ghi source ID/domain, image ID/URL, SHA-256, kích thước ảnh, nguồn giá/tồn kho. Hash hai file metadata đầu vào cũng được ghi để đối chiếu. Việc dùng dữ liệu không hàm ý Amazon hoặc các tác giả tài trợ hay chứng thực ứng dụng này. Giữ thông tin ghi công và giấy phép khi chia sẻ lại ảnh/dataset.
