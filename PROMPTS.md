# Prompts

```
đọc file README.MD và tóm tắt yêu cầu. Sau đó thực thi với ngôn ngữ Golang giúp tôi. đảm bảo structure theo mô hình clean architecture
```

```
Kết quả phải đúng tuyệt đối.
Với mỗi campaign_id tính total_impressions, total_clicks, total_spend, total_conversions.
CTR = total_clicks / total_impressions.
CPA = total_spend / total_conversions. Nếu conversions = 0 thì CPA để trống và loại campaign đó khỏi top CPA.
Xuất đúng 2 file CSV: top10_ctr.csv (CTR cao nhất) và top10_cpa.csv (CPA thấp nhất).
Đúng header, đúng số campaign, đúng thứ tự. Spend và tỉ lệ không được lệch vì float khi cộng hàng chục triệu dòng.
```

```
File đầu vào khoảng 1GB, hơn 26 triệu dòng. 
Không được đọc cả file vào RAM.
Đọc theo stream, bộ nhớ chỉ phụ thuộc số campaign và số worker, không phụ thuộc số dòng.
Chia file để nhiều goroutine parse song song, cắt đúng đầu dòng, không cắt đôi một record.
Mỗi worker tự cộng dồn rồi merge lúc cuối, không lock trên từng dòng.
```

```
Xử lý lỗi cho chắc, đừng để một dòng hỏng làm chết cả job.
File không tồn tại, file rỗng, thư mục thay vì file, header thiếu cột: báo lỗi rõ và thoát khác 0.
Dòng sai số cột, campaign_id rỗng, ngày không phải YYYY-MM-DD, số âm hoặc không phải số, dòng quá dài: bỏ qua, đếm vào malformed, các dòng còn lại vẫn xử lý.
Chấp nhận CRLF, BOM, dòng trống. Ghi file kết quả qua file tạm rồi rename, tránh file CSV viết dở.
```

```
Code phải sạch và dễ đọc.
Tên biến và hàm nói đúng việc nó làm. Không để dead code hay đoạn comment-out.
Chia handler -> usecase -> repository.
Handler chỉ parse flag và gọi usecase.
Usecase chỉ phụ thuộc interface repository.
Repository CSV lo đọc và ghi file.
Domain giữ công thức CTR, CPA, cộng dồn và xếp hạng, không đụng I/O.
```

```
Viết test để chứng minh kết quả đúng, không chỉ chạy thử file lớn.
Test công thức và làm tròn CTR/CPA, campaign conversions = 0, hòa tỉ lệ thì xếp theo campaign_id.
Test parser với dòng hợp lệ và dòng malformed.
Test chia file: 1 worker và nhiều worker phải ra cùng một tổng.
Test usecase bằng repository giả, và một test CLI end-to-end với CSV mẫu trong README.
Chạy go test -race.
```

```
Sau khi xong, chạy trên ad_data.csv thật.
Đối chiếu tổng impressions, clicks, spend, conversions và thứ tự top 10 với một cách tính độc lập.
Ghi lại thời gian chạy và peak memory vào README.
```
