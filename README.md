# New Clean Architecture (Go + Fiber)

Template backend Go dengan **Clean Architecture** — hasil adopsi arsitektur dari proyek Jejama Go, dibuat ringkas namun lengkap semua layer. Perbedaan utama: seluruh kode _wiring_ yang biasanya menumpuk di `main.go` dipindah ke package **`bootstrap`**, sehingga `main.go` hanya memanggil `bootstrap.Run()`.

## Struktur

```
cmd/api/main.go                       # entry point tipis — hanya bootstrap.Run()
internal/
  bootstrap/                          # WIRING: rakit semua layer + graceful shutdown
    bootstrap.go                      # New(): infra → repo → usecase → handler → fiber
    run.go                            # Run(): jalankan server + shutdown
  config/                             # baca konfigurasi dari .env / env vars
  domain/                             # ENTITY + interface Repository (tanpa depend framework)
    user/  product/
  usecase/                            # business logic + kontrak (Cache)
  repository/
    postgres/                         # implementasi Repository (pgx)
    redis/                            # implementasi Cache
  infrastructure/
    database/                         # connection pool PostgreSQL
    cache/                            # client Redis
  delivery/http/
    handler/                          # HTTP handler (parse, validasi, panggil usecase)
    middleware/                       # JWT auth, role guard, request logger
    router.go                         # daftar route
pkg/
  jwt/  response/  validator/         # utilitas lintas layer
migrations/                           # SQL up/down
```

## Alur dependency (Clean Architecture)

```
delivery (handler) → usecase → domain (interface)
                         ↑            ↑
                    repository ── mengimplementasi interface domain
```

Layer dalam (domain, usecase) tidak pernah bergantung pada layer luar (fiber, pgx, redis). Dependency dibalik lewat interface (`domain.Repository`, `usecase.Cache`).

## Menjalankan

```bash
cp .env.example .env      # sesuaikan kredensial DB
# dependensi Go
go mod tidy
# jalankan migrasi bawaan (opsional, bila ingin migrasi otomatis)
./migration help
# jalankan server
go run ./cmd/api
```

Server: `http://localhost:8080` — health check: `GET /api/v1/health`.

## Endpoint

| Method | Path                     | Auth        | Keterangan            |
|--------|--------------------------|-------------|-----------------------|
| POST   | `/api/v1/auth/register`  | -           | Registrasi            |
| POST   | `/api/v1/auth/login`     | -           | Login → access token  |
| GET    | `/api/v1/users/me`       | Bearer      | Profil sendiri        |
| GET    | `/api/v1/products`       | -           | List (cache Redis)    |
| GET    | `/api/v1/products/:id`   | -           | Detail                |
| POST   | `/api/v1/products`       | Bearer      | Buat                  |
| PUT    | `/api/v1/products/:id`   | Bearer      | Ubah (hanya pemilik)  |
| DELETE | `/api/v1/products/:id`   | Bearer      | Hapus (hanya pemilik) |

Redis bersifat opsional — bila tidak tersedia, cache dimatikan dan API tetap berjalan.
