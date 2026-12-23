package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"gorm.io/gorm"

	"jalanyuu-be/internal/middleware"
	"jalanyuu-be/internal/models"
	"jalanyuu-be/internal/services"
	"jalanyuu-be/internal/utils"
)

type UserActivityHandler struct {
	DB      *gorm.DB
	MongoDB *mongo.Database
}

type SaveDestinationRequest struct {
	DestinationID uint   `json:"destination_id" binding:"required" example:"1"`
	FolderName    string `json:"folder_name" example:"Liburan Keluarga"`
}

type CreateReviewRequest struct {
	Rating  int    `json:"rating" binding:"required,min=1,max=5" example:"5"`
	Comment string `json:"comment" binding:"required,min=5" example:"Pemandangan sangat indah dan bersih!"`
}

type UploadPhotoRequest struct {
	URL     string `json:"url" binding:"required,url" example:"https://cdn.jalanyuu.id/photos/sample.jpg"`
	Caption string `json:"caption" example:"Pemandangan matahari terbit"`
}

type StartTripRequest struct {
	DestinationID uint    `json:"destination_id" binding:"required" example:"1"`
	StartLat      float64 `json:"start_lat" binding:"required" example:"-6.2088"`
	StartLng      float64 `json:"start_lng" binding:"required" example:"106.8456"`
}

type CompleteTripRequest struct {
	CurrentLat float64 `json:"current_lat" binding:"required" example:"-6.9175"`
	CurrentLng float64 `json:"current_lng" binding:"required" example:"107.6191"`
}

type CreateReportRequest struct {
	TargetType string `json:"target_type" binding:"required,oneof=review photo" example:"review"`
	TargetID   string `json:"target_id" binding:"required" example:"12"`
	Reason     string `json:"reason" binding:"required,min=5" example:"Mengandung spam atau kata tidak pantas"`
}

// SaveDestination godoc
// @Summary      Simpan destinasi (UC-06)
// @Description  Menyimpan destinasi ke daftar pribadi. Pengelompokan folder khusus tersedia mulai level Looker (>= 2). Memicu pembaruan level otomatis.
// @Tags         User Activity
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      SaveDestinationRequest  true  "Data simpan destinasi"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Router       /saved-destinations [post]
func (h *UserActivityHandler) SaveDestination(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	var req SaveDestinationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	var dest models.Destination
	if err := h.DB.First(&dest, req.DestinationID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return
	}

	var user models.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found", err.Error())
		return
	}

	folder := strings.TrimSpace(req.FolderName)
	if folder == "" || user.Level < models.LevelLooker {
		folder = "Favorit"
	}

	saved := models.SavedDestination{
		UserID:        userID,
		DestinationID: req.DestinationID,
		FolderName:    folder,
	}

	if err := h.DB.Where("user_id = ? AND destination_id = ?", userID, req.DestinationID).
		Assign(models.SavedDestination{FolderName: folder}).
		FirstOrCreate(&saved).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to save destination", err.Error())
		return
	}

	progress, _ := services.RecalculateUserLevel(h.DB, userID)

	utils.Created(c, "Destination saved", gin.H{
		"saved":          saved,
		"level_progress": progress,
	})
}

// ListSavedDestinations godoc
// @Summary      Daftar destinasi tersimpan
// @Description  Menampilkan daftar destinasi yang disimpan pengguna
// @Tags         User Activity
// @Produce      json
// @Security     BearerAuth
// @Param        folder_name  query     string  false  "Filter nama folder"
// @Success      200  {object}  utils.APIResponse
// @Router       /saved-destinations [get]
func (h *UserActivityHandler) ListSavedDestinations(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	query := h.DB.Preload("Destination.Category").Where("user_id = ?", userID)
	if folder := strings.TrimSpace(c.Query("folder_name")); folder != "" {
		query = query.Where("folder_name = ?", folder)
	}

	var items []models.SavedDestination
	if err := query.Order("created_at desc").Find(&items).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to list saved destinations", err.Error())
		return
	}

	utils.Success(c, "Saved destinations retrieved", items)
}

// RemoveSavedDestination godoc
// @Summary      Hapus destinasi tersimpan
// @Description  Menghapus destinasi dari daftar simpan pribadi
// @Tags         User Activity
// @Produce      json
// @Security     BearerAuth
// @Param        destinationId  path      int  true  "ID Destinasi"
// @Success      200  {object}  utils.APIResponse
// @Router       /saved-destinations/{destinationId} [delete]
func (h *UserActivityHandler) RemoveSavedDestination(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	destID, err := strconv.Atoi(c.Param("destinationId"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid destination ID", err.Error())
		return
	}

	if err := h.DB.Where("user_id = ? AND destination_id = ?", userID, destID).Delete(&models.SavedDestination{}).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to remove saved destination", err.Error())
		return
	}

	progress, _ := services.RecalculateUserLevel(h.DB, userID)
	utils.Success(c, "Saved destination removed", gin.H{"level_progress": progress})
}

// CreateReview godoc
// @Summary      Tulis ulasan destinasi (UC-07)
// @Description  Memberi rating (1-5) dan menulis ulasan destinasi. Memperbarui rata-rata rating dan memicu pembaruan level otomatis.
// @Tags         User Activity
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                  true  "ID Destinasi"
// @Param        body  body      CreateReviewRequest  true  "Isi ulasan"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Router       /destinations/{id}/reviews [post]
func (h *UserActivityHandler) CreateReview(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	destID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid destination ID", err.Error())
		return
	}

	var req CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	var dest models.Destination
	if err := h.DB.First(&dest, destID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return
	}

	review := models.Review{
		UserID:        userID,
		DestinationID: uint(destID),
		Rating:        req.Rating,
		Comment:       strings.TrimSpace(req.Comment),
		Status:        models.StatusActive,
	}

	if err := h.DB.Create(&review).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to create review", err.Error())
		return
	}

	// Recalculate destination average rating and review count
	var stats struct {
		Avg   float64
		Count int
	}
	h.DB.Model(&models.Review{}).
		Select("COALESCE(AVG(rating), 0) as avg, COUNT(*) as count").
		Where("destination_id = ? AND status = ?", destID, models.StatusActive).
		Scan(&stats)

	h.DB.Model(&models.Destination{}).Where("id = ?", destID).Updates(map[string]interface{}{
		"avg_rating":   float64(int(stats.Avg*100)) / 100,
		"review_count": stats.Count,
	})

	progress, _ := services.RecalculateUserLevel(h.DB, userID)

	utils.Created(c, "Review submitted", gin.H{
		"review":         review,
		"level_progress": progress,
	})
}

// UploadGalleryPhoto godoc
// @Summary      Unggah foto ke Gallery Wisata (UC-07)
// @Description  Menambahkan foto ke Gallery Wisata (MongoDB). Foto resmi Owner & kontributor level tinggi diprioritaskan.
// @Tags         Gallery
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                 true  "ID Destinasi"
// @Param        body  body      UploadPhotoRequest  true  "Data foto"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Router       /destinations/{id}/gallery [post]
func (h *UserActivityHandler) UploadGalleryPhoto(c *gin.Context) {
	if h.MongoDB == nil {
		utils.Error(c, http.StatusServiceUnavailable, "Gallery storage unavailable", "MongoDB connection is not active")
		return
	}

	userID := c.GetUint(middleware.ContextUserIDKey)
	destID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid destination ID", err.Error())
		return
	}

	var req UploadPhotoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	var dest models.Destination
	if err := h.DB.First(&dest, destID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return
	}

	var user models.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found", err.Error())
		return
	}

	isOfficial := dest.OwnerID != nil && *dest.OwnerID == user.ID
	photo := models.DestinationPhoto{
		ID:            bson.NewObjectID(),
		DestinationID: uint(destID),
		UploaderID:    user.ID,
		UploaderName:  user.Name,
		UploaderRole:  user.Role,
		UploaderLevel: user.Level,
		URL:           strings.TrimSpace(req.URL),
		Caption:       strings.TrimSpace(req.Caption),
		IsOfficial:    isOfficial,
		IsReported:    false,
		Status:        models.StatusActive,
		CreatedAt:     time.Now(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := h.MongoDB.Collection("destination_photos").InsertOne(ctx, photo); err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to save photo", err.Error())
		return
	}

	utils.Created(c, "Photo uploaded to Gallery Wisata", photo)
}

// GetDestinationGallery godoc
// @Summary      Lihat Gallery Wisata
// @Description  Mengambil foto destinasi dengan urutan prioritas: foto resmi Owner -> kontributor level tinggi -> pengunjung lainnya
// @Tags         Gallery
// @Produce      json
// @Param        id   path      int  true  "ID Destinasi"
// @Success      200  {object}  utils.APIResponse
// @Router       /destinations/{id}/gallery [get]
func (h *UserActivityHandler) GetDestinationGallery(c *gin.Context) {
	if h.MongoDB == nil {
		utils.Error(c, http.StatusServiceUnavailable, "Gallery storage unavailable", "MongoDB connection is not active")
		return
	}

	destID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid destination ID", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{
		{Key: "is_official", Value: -1},
		{Key: "uploader_level", Value: -1},
		{Key: "created_at", Value: -1},
	})
	cursor, err := h.MongoDB.Collection("destination_photos").Find(ctx, bson.M{
		"destination_id": uint(destID),
		"status":         models.StatusActive,
	}, opts)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to fetch gallery", err.Error())
		return
	}

	photos := make([]models.DestinationPhoto, 0)
	if err := cursor.All(ctx, &photos); err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to decode gallery", err.Error())
		return
	}

	utils.Success(c, "Gallery Wisata retrieved", photos)
}

// StartTrip godoc
// @Summary      Mulai perjalanan menuju destinasi (UC-08)
// @Description  Memulai catatan perjalanan dengan estimasi jarak dan waktu tempuh
// @Tags         Trips
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      StartTripRequest  true  "Koordinat awal & tujuan"
// @Success      201   {object}  utils.APIResponse
// @Router       /trips/start [post]
func (h *UserActivityHandler) StartTrip(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	var req StartTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	var dest models.Destination
	if err := h.DB.First(&dest, req.DestinationID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return
	}

	dist := utils.HaversineKm(req.StartLat, req.StartLng, dest.Latitude, dest.Longitude)
	trip := models.Trip{
		UserID:           userID,
		DestinationID:    dest.ID,
		StartLat:         req.StartLat,
		StartLng:         req.StartLng,
		EndLat:           dest.Latitude,
		EndLng:           dest.Longitude,
		DistanceKm:       dist,
		EstimatedMinutes: utils.EstimateTravelMinutes(dist),
		Status:           models.StatusOngoing,
		StartedAt:        time.Now(),
	}

	if err := h.DB.Create(&trip).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to start trip", err.Error())
		return
	}

	utils.Created(c, "Trip started", trip)
}

// CompleteTrip godoc
// @Summary      Selesaikan perjalanan (UC-08 & UC-09)
// @Description  Menyelesaikan perjalanan, menghitung jarak tempuh final, dan memperbarui level pengguna otomatis (Guider/Traveler)
// @Tags         Trips
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                  true  "ID Perjalanan"
// @Param        body  body      CompleteTripRequest  true  "Koordinat tiba"
// @Success      200   {object}  utils.APIResponse
// @Router       /trips/{id}/complete [post]
func (h *UserActivityHandler) CompleteTrip(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	tripID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid trip ID", err.Error())
		return
	}

	var req CompleteTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	var trip models.Trip
	if err := h.DB.Where("id = ? AND user_id = ?", tripID, userID).First(&trip).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Trip not found", err.Error())
		return
	}

	if trip.Status == models.StatusCompleted {
		utils.Error(c, http.StatusBadRequest, "Trip already completed", "")
		return
	}

	finalDist := utils.HaversineKm(trip.StartLat, trip.StartLng, req.CurrentLat, req.CurrentLng)
	now := time.Now()
	trip.EndLat = req.CurrentLat
	trip.EndLng = req.CurrentLng
	trip.DistanceKm = finalDist
	trip.Status = models.StatusCompleted
	trip.CompletedAt = &now

	if err := h.DB.Save(&trip).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to complete trip", err.Error())
		return
	}

	progress, _ := services.RecalculateUserLevel(h.DB, userID)

	utils.Success(c, "Trip completed", gin.H{
		"trip":           trip,
		"level_progress": progress,
	})
}

// ListMyTrips godoc
// @Summary      Riwayat perjalanan saya
// @Description  Menampilkan daftar perjalanan pengguna untuk tracking progres Guider dan Traveler
// @Tags         Trips
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  utils.APIResponse
// @Router       /trips [get]
func (h *UserActivityHandler) ListMyTrips(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	var trips []models.Trip
	if err := h.DB.Preload("Destination").Where("user_id = ?", userID).Order("started_at desc").Find(&trips).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to fetch trips", err.Error())
		return
	}
	utils.Success(c, "Trips retrieved", trips)
}

// CreateReport godoc
// @Summary      Laporkan ulasan atau foto
// @Description  Mengirim laporan moderasi untuk ulasan atau foto yang melanggar ketentuan
// @Tags         User Activity
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CreateReportRequest  true  "Detail laporan"
// @Success      201   {object}  utils.APIResponse
// @Router       /reports [post]
func (h *UserActivityHandler) CreateReport(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	var req CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	report := models.Report{
		ReporterID: userID,
		TargetType: req.TargetType,
		TargetID:   strings.TrimSpace(req.TargetID),
		Reason:     strings.TrimSpace(req.Reason),
		Status:     models.StatusPending,
	}

	if err := h.DB.Create(&report).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to create report", err.Error())
		return
	}

	utils.Created(c, "Report submitted for admin review", report)
}
