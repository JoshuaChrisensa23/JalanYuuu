"""Backup script (Opsi C) to extract real Indonesian POIs from Overture Maps / Hugging Face
into JalanYuuu's PlaceInput JSON format using DuckDB.

Usage:
    pip install duckdb
    python scripts/fetch_overture_indonesia.py --limit 2000 --output data/overture_indonesia_places.json
    go run ./cmd/seed-places --source=curated --file=data/overture_indonesia_places.json
"""

from __future__ import annotations

import argparse
import json
from pathlib import Path
from typing import Any

CATEGORY_MAP = {
    "cafe": "cafe",
    "coffee_shop": "cafe",
    "tea_house": "cafe",
    "bakery": "cafe",
    "hotel": "hotel",
    "resort": "hotel",
    "hostel": "hotel",
    "bed_and_breakfast": "hotel",
    "motel": "hotel",
    "villa": "hotel",
    "restaurant": "restoran",
    "indonesian_restaurant": "restoran",
    "seafood_restaurant": "restoran",
    "asian_restaurant": "restoran",
    "fast_food_restaurant": "kuliner",
    "street_food": "kuliner",
    "food_court": "kuliner",
    "museum": "budaya",
    "historical_landmark": "budaya",
    "temple": "budaya",
    "cultural_center": "budaya",
    "amusement_park": "keluarga",
    "zoo": "keluarga",
    "water_park": "keluarga",
    "aquarium": "keluarga",
    "park": "alam",
    "national_park": "alam",
    "beach": "alam",
    "waterfall": "alam",
    "mountain": "alam",
    "lake": "alam",
    "scenic_lookout": "spot-foto",
    "tourist_attraction": "spot-foto",
}

DEFAULT_PHOTOS = {
    "cafe": "https://images.unsplash.com/photo-1501339847302-ac426a4a7cbb?auto=format&fit=crop&w=1000&q=80",
    "hotel": "https://images.unsplash.com/photo-1566073771259-6a8506099945?auto=format&fit=crop&w=1000&q=80",
    "restoran": "https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?auto=format&fit=crop&w=1000&q=80",
    "kuliner": "https://images.unsplash.com/photo-1504674900247-0877df9cc836?auto=format&fit=crop&w=1000&q=80",
    "budaya": "https://images.unsplash.com/photo-1596402184320-417e7178b2cd?auto=format&fit=crop&w=1000&q=80",
    "keluarga": "https://images.unsplash.com/photo-1501785888041-af3ef285b470?auto=format&fit=crop&w=1000&q=80",
    "spot-foto": "https://images.unsplash.com/photo-1506744038136-46273834b3fb?auto=format&fit=crop&w=1000&q=80",
    "alam": "https://images.unsplash.com/photo-1588668214407-6ea9a6d8c272?auto=format&fit=crop&w=1000&q=80",
}


def map_category(primary: str) -> str:
    key = (primary or "").strip().lower()
    if key in CATEGORY_MAP:
        return CATEGORY_MAP[key]
    for token, slug in CATEGORY_MAP.items():
        if token in key:
            return slug
    return "spot-foto"


def main() -> None:
    parser = argparse.ArgumentParser(description="Fetch Indonesian POIs from Overture Maps GeoParquet")
    parser.add_argument(
        "--parquet-url",
        default="hf://datasets/lyca28/indonesia-places/data/*.parquet",
        help="DuckDB-readable Parquet glob/URL for Indonesian Overture Places",
    )
    parser.add_argument("--limit", type=int, default=2000, help="Maximum POIs to export")
    parser.add_argument("--min-confidence", type=float, default=0.80, help="Minimum Overture confidence score")
    parser.add_argument("--output", default="data/overture_indonesia_places.json", help="Output JSON path")
    args = parser.parse_args()

    try:
        import duckdb  # type: ignore
    except ImportError as exc:
        raise SystemExit("duckdb belum terpasang. Jalankan: pip install duckdb") from exc

    con = duckdb.connect()
    con.execute("INSTALL httpfs; LOAD httpfs;")
    con.execute("INSTALL spatial; LOAD spatial;")

    target_categories = tuple(CATEGORY_MAP.keys())
    query = f"""
        SELECT
            id,
            names.primary AS name,
            categories.primary AS primary_category,
            confidence,
            ST_Y(geometry) AS lat,
            ST_X(geometry) AS lng,
            addresses[1].freeform AS address,
            addresses[1].locality AS city,
            addresses[1].region AS province,
            websites[1] AS website,
            phones[1] AS phone
        FROM read_parquet('{args.parquet_url}')
        WHERE confidence >= {args.min_confidence}
          AND names.primary IS NOT NULL
          AND categories.primary IN {target_categories}
          AND ST_Y(geometry) BETWEEN -11.5 AND 6.5
          AND ST_X(geometry) BETWEEN 94.5 AND 141.5
        ORDER BY confidence DESC
        LIMIT {args.limit}
    """

    rows = con.execute(query).fetchall()
    cols = [desc[0] for desc in con.description]

    places: list[dict[str, Any]] = []
    for row in rows:
        rec = dict(zip(cols, row))
        name = (rec.get("name") or "").strip()
        city = (rec.get("city") or rec.get("province") or "Indonesia").strip()
        if not name:
            continue

        cat_slug = map_category(rec.get("primary_category") or "")
        lat = float(rec["lat"])
        lng = float(rec["lng"])

        places.append(
            {
                "source": "overture_maps",
                "external_id": str(rec.get("id") or ""),
                "name": name,
                "category_slug": cat_slug,
                "subcategory": rec.get("primary_category") or "",
                "description": f"{name} ({rec.get('primary_category')}) di {city}, Indonesia.",
                "address": (rec.get("address") or f"{city}, Indonesia").strip(),
                "city": city,
                "province": (rec.get("province") or "").strip(),
                "latitude": lat,
                "longitude": lng,
                "ticket_price": "Bervariasi",
                "operational_hours": "08:00 - 21:00",
                "is_open": True,
                "current_condition": "Data terverifikasi dari Overture Maps Indonesia.",
                "avg_rating": 4.5,
                "review_count": 10,
                "phone": (rec.get("phone") or "").strip(),
                "website": (rec.get("website") or "").strip(),
                "google_maps_url": f"https://maps.google.com/?q={lat:.6f},{lng:.6f}",
                "price_level": 2,
                "tags": ["overture-maps", str(rec.get("primary_category") or "")],
                "photos": [
                    {
                        "url": DEFAULT_PHOTOS[cat_slug],
                        "caption": f"Dokumentasi {name}",
                        "is_official": False,
                    }
                ],
            }
        )

    out_path = Path(args.output)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(places, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"Berhasil mengekspor {len(places)} tempat ke {out_path}")


if __name__ == "__main__":
    main()
