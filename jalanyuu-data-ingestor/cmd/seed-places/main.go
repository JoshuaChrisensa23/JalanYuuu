package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"jalanyuu-shared/pkg/config"
	"jalanyuu-shared/pkg/database"
	"jalanyuu-data-ingestor/internal/ingestor"
)

func main() {
	source := flag.String("source", "all", "Sumber data: all | curated | kaggle | osm | google")
	curatedFile := flag.String("file", "data/indonesia_places.json", "Path ke file JSON dataset kurasi Indonesia")
	kaggleFile := flag.String("kaggle-file", "data/kaggle_indonesia_tourism.csv", "Path ke file CSV dataset Kaggle Indonesia Tourism Destination")
	osmLimit := flag.Int("osm-limit", 12, "Batas maksimal tempat wisata per wilayah dari OpenStreetMap Overpass")
	googleLimit := flag.Int("google-limit", 10, "Batas maksimal hasil per query Google Places API")
	googlePhotos := flag.Bool("google-photos", true, "Ambil URL foto asli dari Google Places Photo API (New)")
	dryRun := flag.Bool("dry-run", false, "Ambil data dan tampilkan ringkasan tanpa menulis ke database")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("gagal memuat konfigurasi: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()

	var collected []ingestor.PlaceInput
	selectedSource := strings.ToLower(strings.TrimSpace(*source))

	if selectedSource == "all" || selectedSource == "curated" {
		curated, err := ingestor.LoadCuratedJSON(*curatedFile)
		if err != nil {
			log.Fatalf("gagal memuat dataset kurasi: %v", err)
		}
		log.Printf("[Curated Web] Memuat %d tempat wisata Indonesia dari %s", len(curated), *curatedFile)
		collected = append(collected, curated...)
	}

	if selectedSource == "all" || selectedSource == "kaggle" {
		if _, statErr := os.Stat(*kaggleFile); statErr == nil {
			kPlaces, err := ingestor.LoadKaggleTourismCSV(*kaggleFile)
			if err != nil {
				log.Printf("[Kaggle CSV] Peringatan: %v", err)
			} else {
				log.Printf("[Kaggle CSV] Memuat %d tempat wisata Indonesia dari %s", len(kPlaces), *kaggleFile)
				collected = append(collected, kPlaces...)
			}
		} else if selectedSource == "kaggle" {
			log.Fatalf("file Kaggle CSV tidak ditemukan di %s", *kaggleFile)
		}
	}

	if selectedSource == "all" || selectedSource == "google" {
		googleKey := strings.TrimSpace(os.Getenv("GOOGLE_PLACES_API_KEY"))
		if googleKey == "" {
			googleKey = strings.TrimSpace(os.Getenv("PLACE_API_KEY_GOOGLE"))
		}
		if googleKey != "" {
			gPlaces, err := ingestor.FetchFromGooglePlaces(ctx, googleKey, *googleLimit, *googlePhotos)
			if err != nil {
				log.Printf("[Google Places] Peringatan: %v", err)
			} else {
				log.Printf("[Google Places] Mengambil %d tempat wisata Indonesia", len(gPlaces))
				collected = append(collected, gPlaces...)
			}
		} else if selectedSource == "google" {
			log.Fatalf("GOOGLE_PLACES_API_KEY atau PLACE_API_KEY_GOOGLE belum diset di environment / .env")
		} else {
			log.Printf("[Google Places] Dilewati (GOOGLE_PLACES_API_KEY / PLACE_API_KEY_GOOGLE tidak diset; menggunakan Curated + OpenStreetMap live)")
		}
	}

	if selectedSource == "all" || selectedSource == "osm" {
		osmPlaces, err := ingestor.FetchFromOverpass(ctx, *osmLimit)
		if err != nil {
			log.Printf("[OSM Overpass] Peringatan: %v", err)
		} else {
			log.Printf("[OSM Overpass] Mengambil %d tempat wisata live dari OpenStreetMap Indonesia", len(osmPlaces))
			collected = append(collected, osmPlaces...)
		}
	}

	deduped := ingestor.DeduplicatePlaces(collected)
	log.Printf("[Deduplikasi] Total siap proses: %d tempat unik (dari %d entri mentah)", len(deduped), len(collected))

	if *dryRun {
		printCategorySummary(deduped)
		return
	}

	pgDB, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatalf("koneksi PostgreSQL gagal: %v", err)
	}

	mongoClient, mongoDB, err := database.ConnectMongo(cfg)
	if err != nil {
		log.Fatalf("koneksi MongoDB gagal: %v", err)
	}
	defer func() {
		dCtx, dCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer dCancel()
		_ = mongoClient.Disconnect(dCtx)
	}()

	stats, err := ingestor.InjectDualDB(ctx, pgDB, mongoDB, deduped, selectedSource)
	if err != nil {
		log.Fatalf("injeksi dual-database gagal: %v", err)
	}

	fmt.Println("\n=== Ringkasan Injeksi Dual-Database JalanYuuu ===")
	fmt.Printf("Total tempat diproses     : %d\n", stats.TotalProcessed)
	fmt.Printf("PostgreSQL - Created      : %d destinations\n", stats.PGDestinationsCreated)
	fmt.Printf("PostgreSQL - Updated      : %d destinations\n", stats.PGDestinationsUpdated)
	fmt.Printf("PostgreSQL - Reviews      : %d reviews baru\n", stats.PGReviewsInserted)
	fmt.Printf("MongoDB - Photos Upserted : %d destination_photos\n", stats.MongoPhotosUpserted)
	fmt.Printf("MongoDB - Meta Upserted   : %d destination_metadata\n", stats.MongoMetaUpserted)
	fmt.Println("Distribusi per kategori:")
	keys := make([]string, 0, len(stats.CategoryBreakdown))
	for k := range stats.CategoryBreakdown {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("  - %-10s: %d\n", k, stats.CategoryBreakdown[k])
	}
}

func printCategorySummary(places []ingestor.PlaceInput) {
	counts := make(map[string]int)
	for _, p := range places {
		counts[p.CategorySlug]++
	}
	fmt.Println("\n=== Dry Run Summary ===")
	for k, v := range counts {
		fmt.Printf("  - %-10s: %d\n", k, v)
	}
}
