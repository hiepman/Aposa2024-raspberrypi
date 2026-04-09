# Power Count Upload Tool

## Mục đích
Chương trình này dùng để:

- Đọc dữ liệu `powerGoodCount` từ file `system.json`
- Lưu trạng thái đếm trước đó vào file state
- Tính tổng số lần `powerGoodCount` theo kiểu cộng dồn
- Xử lý trường hợp counter upstream bị reset sau reboot / mất điện
- Upload giá trị tổng tích lũy lên server qua HTTP POST

---

## File liên quan

- `main-hiep7.go`: chương trình chính
- `system.json`: dữ liệu nguồn từ hệ thống
- `powercount_state.json`: file lưu trạng thái cộng dồn

---

## Logic hoạt động

### 1. Lần đầu tiên chạy
- Lấy `powerGoodCount` hiện tại làm giá trị ban đầu
	raw = powerGoodCount	
- Ví dụ: raw = 1 -> total = 1

### 2. Khi raw tăng bình thường
- Ví dụ: lastRaw = 1, currentRaw = 2
- Delta = 1
- Total = total cũ + 1

### 3. Khi raw bị reset
- Ví dụ: lastRaw = 2, currentRaw = 1
- Hiểu là counter upstream đã reset
- Total = total cũ + currentRaw

---

## Cấu hình hiện tại

Trong code đang dùng các giá trị:

- `systemFilePath = /root/src/system.json`
- `stateFilePath = /root/src2/powercount_state.json`
- `uploadURL = http://115.78.227.83:10070/upload`
- `deviceName = APOSA3`

---

## Cách chạy

### Chạy trực tiếp
```bash
go run main-hiep7.go hoặc ./main
### Chạy tự động
/etc/systemd/system/powercount.service
