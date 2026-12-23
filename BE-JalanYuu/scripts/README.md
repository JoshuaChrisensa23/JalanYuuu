# Rencana Cadangan (Opsi C) — Overture Maps Indonesia

Jika suatu saat Anda membutuhkan ribuan hingga puluhan ribu data POI tambahan di seluruh Indonesia (cafe, restoran, hotel, wisata alam, museum, taman), gunakan script cadangan ini yang menarik subset Indonesia dari **Overture Maps / Hugging Face (`lyca28/indonesia-places`)**.

## Langkah Menjalankan

1. Pastikan Python 3.10+ tersedia dan pasang `duckdb`:
   ```powershell
   pip install duckdb
   ```

2. Jalankan script dari folder `BE-JalanYuu`:
   ```powershell
   python scripts/fetch_overture_indonesia.py --limit 2000 --min-confidence 0.85 --output data/overture_indonesia_places.json
   ```

3. Injeksikan hasilnya ke PostgreSQL dan MongoDB menggunakan program Go yang sudah ada:
   ```powershell
   go run ./cmd/seed-places --source=curated --file=data/overture_indonesia_places.json
   ```
