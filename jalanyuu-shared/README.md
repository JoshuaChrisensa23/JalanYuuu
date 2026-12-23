# jalanyuu-shared

Shared Go module untuk seluruh microservice JalanYuuu:
- `pkg/config`: Loader konfigurasi `.env` (PostgreSQL, MongoDB, JWT, Google API Key)
- `pkg/database`: Koneksi PostgreSQL (GORM AutoMigrate + seed) & MongoDB
- `pkg/models`: Domain models (`User`, `Category`, `Destination`, `DestinationOffering`, `Geofence`, `GeofenceEvent`, `Review`, `Trip`, `OwnerClaim`, `Report`, dll.)
- `pkg/middleware`: `JWTAuth`, `OptionalAuth`, `RequireRole`
- `pkg/utils`: `HaversineKm`, `EstimateTravelMinutes`, `GenerateToken`, `ParseToken`, `APIResponse`
- `pkg/level`: Engine evaluasi otomatis 5 level (`NewBee` → `Traveler`)

## Verifikasi
```bash
go test ./... -v
```
