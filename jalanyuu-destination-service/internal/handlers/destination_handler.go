package handlers

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"gorm.io/gorm"

	"jalanyuu-shared/pkg/middleware"
	"jalanyuu-shared/pkg/models"
	"jalanyuu-destination-service/internal/services"
	"jalanyuu-shared/pkg/utils"
)

type DestinationHandler struct {
	DB      *gorm.DB
	MongoDB *mongo.Database
}

type DestinationWithDistance struct {
	models.Destination
	DistanceKm       float64 `json:"distance_km"`
	EstimatedMinutes int     `json:"estimated_minutes"`
	MatchScore       float64 `json:"match_score,omitempty"`
}

// ListCategories godoc
// @Summary      Daftar kategori destinasi
// @Description  Mengambil seluruh kategori wisata beserta icon lokasi disesuaikan
// @Tags         Destinations
// @Produce      json
// @Success      200  {object}  utils.APIResponse
// @Router       /categories [get]
func (h *DestinationHandler) ListCategories(c *gin.Context) {
	var categories []models.Category
	if err := h.DB.Order("id asc").Find(&categories).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to fetch categories", err.Error())
		return
	}
	utils.Success(c, "Categories retrieved", categories)
}

// GetLiveMaps godoc
// @Summary      Jelajah Live Time Maps (UC-02)
// @Description  Menampilkan pin destinasi di sekitar koordinat pengguna beserta jarak tempuh, perkiraan waktu, dan icon kategori
// @Tags         Maps
// @Produce      json
// @Param        lat        query     number  false  "Latitude pengguna"  default(-6.2088)
// @Param        lng        query     number  false  "Longitude pengguna" default(106.8456)
// @Param        radius_km  query     number  false  "Radius pencarian (km)" default(25)
// @Param        category_id query    int     false  "Filter ID kategori"
// @Success      200  {object}  utils.APIResponse
// @Router       /maps/nearby [get]
func (h *DestinationHandler) GetLiveMaps(c *gin.Context) {
	lat, lng := parseLatLng(c)
	radiusKm := parseFloatQuery(c, "radius_km", 25.0)
	if radiusKm <= 0 {
		radiusKm = 25.0
	}

	query := h.DB.Preload("Category").Where("destinations.status = ?", models.StatusApproved)
	if catID := c.Query("category_id"); catID != "" {
		query = query.Where("destinations.category_id = ?", catID)
	}
	if catSlug := strings.TrimSpace(c.Query("category_slug")); catSlug != "" {
		query = query.Joins("JOIN categories ON categories.id = destinations.category_id").
			Where("LOWER(categories.slug) = ?", strings.ToLower(catSlug))
	}

	var destinations []models.Destination
	if err := query.Find(&destinations).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to load map pins", err.Error())
		return
	}

	results := make([]DestinationWithDistance, 0)
	for _, d := range destinations {
		dist := utils.HaversineKm(lat, lng, d.Latitude, d.Longitude)
		if dist <= radiusKm {
			results = append(results, DestinationWithDistance{
				Destination:      d,
				DistanceKm:       dist,
				EstimatedMinutes: utils.EstimateTravelMinutes(dist),
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].DistanceKm < results[j].DistanceKm
	})

	utils.Success(c, "Live map destinations retrieved", gin.H{
		"center": gin.H{"lat": lat, "lng": lng, "radius_km": radiusKm},
		"items":  results,
	})
}

// SearchDestinations godoc
// @Summary      Pencarian Terupdate & Penyaring (UC-03)
// @Description  Mencari destinasi berdasarkan kata kunci, kategori, kota, jarak maksimal, rating minimal, dan status buka
// @Tags         Destinations
// @Produce      json
// @Param        q               query     string  false  "Kata kunci nama/deskripsi/alamat"
// @Param        category_id     query     int     false  "Filter ID kategori"
// @Param        city            query     string  false  "Filter kota"
// @Param        min_rating      query     number  false  "Rating minimal (1-5)"
// @Param        max_distance_km query     number  false  "Jarak maksimal dari pengguna (km)"
// @Param        is_open         query     bool    false  "Filter sedang buka (true/false)"
// @Param        lat             query     number  false  "Latitude pengguna"
// @Param        lng             query     number  false  "Longitude pengguna"
// @Success      200  {object}  utils.APIResponse
// @Router       /destinations [get]
func (h *DestinationHandler) SearchDestinations(c *gin.Context) {
	lat, lng := parseLatLng(c)
	maxDist := parseFloatQuery(c, "max_distance_km", 0)
	minRating := parseFloatQuery(c, "min_rating", 0)

	query := h.DB.Preload("Category").Where("destinations.status = ?", models.StatusApproved)

	if q := strings.TrimSpace(c.Query("q")); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		query = query.Where("LOWER(destinations.name) LIKE ? OR LOWER(destinations.description) LIKE ? OR LOWER(destinations.address) LIKE ?", like, like, like)
	}
	if catID := c.Query("category_id"); catID != "" {
		query = query.Where("destinations.category_id = ?", catID)
	}
	if catSlug := strings.TrimSpace(c.Query("category_slug")); catSlug != "" {
		query = query.Joins("JOIN categories ON categories.id = destinations.category_id").
			Where("LOWER(categories.slug) = ?", strings.ToLower(catSlug))
	}
	if city := strings.TrimSpace(c.Query("city")); city != "" {
		query = query.Where("LOWER(destinations.city) LIKE ?", "%"+strings.ToLower(city)+"%")
	}
	if minRating > 0 {
		query = query.Where("destinations.avg_rating >= ?", minRating)
	}
	isOpenStr := c.Query("is_open")
	if isOpenStr == "" {
		isOpenStr = c.Query("is_open_now")
	}
	if isOpenStr != "" {
		if isOpen, err := strconv.ParseBool(isOpenStr); err == nil {
			query = query.Where("destinations.is_open = ?", isOpen)
		}
	}

	var destinations []models.Destination
	if err := query.Find(&destinations).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to search destinations", err.Error())
		return
	}

	results := make([]DestinationWithDistance, 0, len(destinations))
	for _, d := range destinations {
		dist := utils.HaversineKm(lat, lng, d.Latitude, d.Longitude)
		if maxDist > 0 && dist > maxDist {
			continue
		}
		results = append(results, DestinationWithDistance{
			Destination:      d,
			DistanceKm:       dist,
			EstimatedMinutes: utils.EstimateTravelMinutes(dist),
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].AvgRating == results[j].AvgRating {
			return results[i].DistanceKm < results[j].DistanceKm
		}
		return results[i].AvgRating > results[j].AvgRating
	})

	utils.Success(c, "Destinations retrieved", results)
}

// GetTop5Rating godoc
// @Summary      Top 5 Rating Destinasi (UC-04)
// @Description  Menampilkan 5 destinasi dengan penilaian tertinggi di area sekitar pengguna
// @Tags         Destinations
// @Produce      json
// @Param        lat         query     number  false  "Latitude pengguna"
// @Param        lng         query     number  false  "Longitude pengguna"
// @Param        radius_km   query     number  false  "Radius area sekitar (km)" default(50)
// @Param        category_id query     int     false  "Filter kategori opsional"
// @Success      200  {object}  utils.APIResponse
// @Router       /destinations/top-rating [get]
func (h *DestinationHandler) GetTop5Rating(c *gin.Context) {
	lat, lng := parseLatLng(c)
	radiusKm := parseFloatQuery(c, "radius_km", 50.0)

	query := h.DB.Preload("Category").Where("destinations.status = ?", models.StatusApproved)
	if catID := c.Query("category_id"); catID != "" {
		query = query.Where("destinations.category_id = ?", catID)
	}
	if catSlug := strings.TrimSpace(c.Query("category_slug")); catSlug != "" {
		query = query.Joins("JOIN categories ON categories.id = destinations.category_id").
			Where("LOWER(categories.slug) = ?", strings.ToLower(catSlug))
	}

	var destinations []models.Destination
	if err := query.Order("avg_rating desc, review_count desc").Find(&destinations).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to load top 5 destinations", err.Error())
		return
	}

	results := make([]DestinationWithDistance, 0, 5)
	for _, d := range destinations {
		dist := utils.HaversineKm(lat, lng, d.Latitude, d.Longitude)
		if dist <= radiusKm {
			results = append(results, DestinationWithDistance{
				Destination:      d,
				DistanceKm:       dist,
				EstimatedMinutes: utils.EstimateTravelMinutes(dist),
			})
			if len(results) == 5 {
				break
			}
		}
	}

	utils.Success(c, "Top 5 rating destinations retrieved", results)
}

// GetTop10Recommendations godoc
// @Summary      Top 10 Rekomendasi Tersesuaikan (UC-04)
// @Description  Mengurutkan 10 destinasi terbaik berdasarkan preferensi minat pengguna (jika login), kualitas ulasan, dan kedekatan jarak
// @Tags         Destinations
// @Produce      json
// @Security     BearerAuth
// @Param        lat  query     number  false  "Latitude pengguna"
// @Param        lng  query     number  false  "Longitude pengguna"
// @Success      200  {object}  utils.APIResponse
// @Router       /destinations/recommendations [get]
func (h *DestinationHandler) GetTop10Recommendations(c *gin.Context) {
	lat, lng := parseLatLng(c)

	prefSet := make(map[string]bool)
	if userIDVal, exists := c.Get(middleware.ContextUserIDKey); exists {
		if userID, ok := userIDVal.(uint); ok {
			var user models.User
			if err := h.DB.First(&user, userID).Error; err == nil && user.Preferences != "" {
				for _, slug := range strings.Split(user.Preferences, ",") {
					trimmed := strings.ToLower(strings.TrimSpace(slug))
					if trimmed != "" {
						prefSet[trimmed] = true
					}
				}
			}
		}
	}

	var destinations []models.Destination
	if err := h.DB.Preload("Category").Where("status = ?", models.StatusApproved).Find(&destinations).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to load recommendations", err.Error())
		return
	}

	results := make([]DestinationWithDistance, 0, len(destinations))
	for _, d := range destinations {
		dist := utils.HaversineKm(lat, lng, d.Latitude, d.Longitude)
		// Composite score: rating (0..50) + proximity bonus (0..30) + preference match (+25)
		proximityScore := 30.0 / (1.0 + dist/10.0)
		prefBonus := 0.0
		if prefSet[strings.ToLower(d.Category.Slug)] {
			prefBonus = 25.0
		}
		score := (d.AvgRating * 10.0) + proximityScore + prefBonus

		results = append(results, DestinationWithDistance{
			Destination:      d,
			DistanceKm:       dist,
			EstimatedMinutes: utils.EstimateTravelMinutes(dist),
			MatchScore:       float64(int(score*100)) / 100,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].MatchScore > results[j].MatchScore
	})

	if len(results) > 10 {
		results = results[:10]
	}

	utils.Success(c, "Top 10 recommendations retrieved", results)
}

// GetDestinationDetail godoc
// @Summary      Detail, Galeri & Kondisi Destinasi (UC-05)
// @Description  Menampilkan detail lengkap destinasi, estimasi jarak/waktu, kondisi terkini, ulasan, dan Gallery Wisata berprioritas
// @Tags         Destinations
// @Produce      json
// @Param        id   path      int     true   "ID Destinasi"
// @Param        lat  query     number  false  "Latitude pengguna"
// @Param        lng  query     number  false  "Longitude pengguna"
// @Success      200  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Router       /destinations/{id} [get]
func (h *DestinationHandler) GetDestinationDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid destination ID", err.Error())
		return
	}

	var dest models.Destination
	if err := h.DB.Preload("Category").First(&dest, id).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return
	}

	lat, lng := parseLatLng(c)
	dist := utils.HaversineKm(lat, lng, dest.Latitude, dest.Longitude)

	var reviews []models.Review
	_ = h.DB.Preload("User").
		Where("destination_id = ? AND status = ?", dest.ID, models.StatusActive).
		Order("created_at desc").
		Limit(20).
		Find(&reviews).Error

	var offerings []models.DestinationOffering
	_ = h.DB.Where("destination_id = ?", dest.ID).
		Order("sort_order asc, price asc, id asc").
		Find(&offerings).Error

	photos := make([]models.DestinationPhoto, 0)
	var metadata *models.DestinationMetadata
	if h.MongoDB != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		opts := options.Find().SetSort(bson.D{
			{Key: "is_official", Value: -1},
			{Key: "uploader_level", Value: -1},
			{Key: "created_at", Value: -1},
		}).SetLimit(30)
		cursor, err := h.MongoDB.Collection("destination_photos").Find(ctx, bson.M{
			"destination_id": dest.ID,
			"status":         models.StatusActive,
		}, opts)
		if err == nil {
			_ = cursor.All(ctx, &photos)
		}

		var meta models.DestinationMetadata
		if err := h.MongoDB.Collection("destination_metadata").FindOne(ctx, bson.M{
			"destination_id": dest.ID,
		}).Decode(&meta); err == nil {
			metadata = &meta
		}
	}

	resp := gin.H{
		"destination":       dest,
		"distance_km":       dist,
		"estimated_minutes": utils.EstimateTravelMinutes(dist),
		"reviews":           reviews,
		"gallery":           photos,
		"offerings":         offerings,
		"offering_schema":   services.GetOfferingSchema(dest.Category.Slug),
	}
	if metadata != nil {
		resp["metadata"] = metadata
	}

	utils.Success(c, "Destination detail retrieved", resp)
}

func parseLatLng(c *gin.Context) (float64, float64) {
	lat := parseFloatQuery(c, "lat", -6.2088)
	lng := parseFloatQuery(c, "lng", 106.8456)
	return lat, lng
}

func parseFloatQuery(c *gin.Context, key string, fallback float64) float64 {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	val, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fallback
	}
	return val
}
