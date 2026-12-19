# Rent A Bike

Project final backend untuk rental kendaraan. Admin bisa masukin kendaraan ke katalog dan bisa lihat semua riwayat sewa, sedangkan user bisa booking berdasarkan tanggal. Kalau kendaraan dihapus dari katalog, riwayat sewanya masih bisa dibaca.

Projek dibuat dengan Go, Gin, GORM, PostgreSQL, dan Redis. PostgreSQL untuk menyimpan akun, kendaraan, dan transaksi. Redis dipakai buat simpan sesi login. Waktu logout, sesi di Redis akan dihapus dan token itu langsung ditolak.

## Cara jalanin

Butuh Go 1.26.5. PostgreSQL sama Redis bisa dinyalain bareng lewat Docker Compose. Dari folder project, isi password yang sama dengan `database.postgre.url` dan `redis.password` di `environment/config.json`, lalu jalanin ini di PowerShell.

```powershell
$env:POSTGRES_PASSWORD = Read-Host 'Password PostgreSQL' -MaskInput
$env:REDIS_PASSWORD = Read-Host 'Password Redis' -MaskInput
docker compose up -d --build --wait
```

Dockerfile membuat semua tabel yang diperlukan saat database baru pertama kali dibuat, sekaligus jalanin redis.

Setelah database siap, jalanin aplikasi dari folder project.

```powershell
go run main.go
```

Coba buka [localhost:9991/ping](http://localhost:9991/ping). Kalau jalan, responsnya `"berhasil terkoneksi"`.

## Endpoint

Base URL lokal `http://localhost:9991`. Untuk endpoint yang butuh login, ambil `data.token` dari respons login dan kirim sebagai header `Authorization: Bearer <token>`. Untuk request dengan body JSON, pakai `Content-Type: application/json`.

| Method | Path | Akses |
| --- | --- | --- |
| GET | `/ping` | Publik |
| POST | `/rent_a_bike/authorization/v1/register` | Publik |
| POST | `/rent_a_bike/authorization/v1/login` | Publik |
| GET | `/rent_a_bike/authorization/v1/log-out` | Login |
| PATCH | `/rent_a_bike/authorization/v1/change-username` | Login |
| PATCH | `/rent_a_bike/authorization/v1/change-password` | Login |
| GET | `/rent_a_bike/catalog/v1/item-list?limit=10&page=1` | Publik |
| GET | `/rent_a_bike/catalog/v1/item?itemId=1` | Publik |
| POST | `/rent_a_bike/catalog/v1/add-item` | Admin |
| PUT | `/rent_a_bike/catalog/v1/edit-item` | Admin |
| DELETE | `/rent_a_bike/catalog/v1/delete-item?itemId=1` | Admin |
| POST | `/rent_a_bike/rental/v1/new-rental` | Login |
| GET | `/rent_a_bike/rental/v1/rental-list?limit=10&page=1&order=r.id&sort=asc` | Admin |

### Contoh tes booking

1. Daftar user dengan body seperti `{"name":"Rani","username":"rani","role":"user","password":"DemoPass1234","confirm_password":"DemoPass1234"}`.
2. Daftar user lagi tapi admin dengan body seperti `{"name":"Admin","username":"Admin","role":"admin","password":"admin123","confirm_password":"admin123"}`. Login pakai `username` dan `password`.
3. Pakai token admin buat tambah kendaraan. Contoh body untuk `add-item` ada di bawah. Pakai `data.id` dari responsnya untuk booking. Untuk `edit-item`, kirim body yang sama dengan tambahan `id`.

```json
{
    "name" : "Honda Tiger"
    ,"vehicle_number" : "B 1998 TGR"
    ,"price" : 500000
    ,"description" : "Honda Tiger Manual Transmission Tahun 1998"
    ,"vehicle_detail" : {
        "body_number" : "TKD123049ZZZ"
        ,"machine_number" : "QAaaaaa22w1"
        ,"color" : "Black"
        ,"CC" : 200
    }

}
```

3. Pakai token user buat hit `new-rental`. Ganti `item_id` dengan ID kendaraan yang tadi dibuat.

```json
{
  "item_id": 1,
  "start_date": "2027-01-10T00:00:00Z",
  "end_date": "2027-01-12T00:00:00Z",
  "price": 500000
}
```

Contoh ini menghasilkan sewa 2 hari. Tanggal selesai adalah tanggal pengembalian. Coba booking lagi di tanggal yang bentrok untuk kendaraan yang sama. Booking kedua harus ditolak.

4. Buka `rental-list` pakai token admin. Kalau kendaraan tadi dihapus, item hilang dari katalog, booking baru ditolak, dan riwayat sewa masih muncul di list admin.
5. Panggil `log-out` pakai token user tanpa body. Coba booking lagi pakai token yang sama. Responsnya harus `401`.

## Struktur project

- `app/route` daftar route dan middleware.
- `app/features` dibagi jadi authorization, catalog, dan rental. Handler baca request, usecase pegang business logic, dan repository untuk query ke postgres.
- `common` isinya config, helper, dan kode yang biasanya dipakai oleh semua feature kayak respons JSON, logging, dan middleware.
- `internal/model/postgres` isinya model tabel. `rentals` nyambung ke `users` dan `items` lewat `user_id` dan `item_id`.


