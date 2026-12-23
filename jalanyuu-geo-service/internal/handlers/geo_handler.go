package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"jalanyuu-shared/pkg/config"
	"jalanyuu-shared/pkg/middleware"
	"jalanyuu-shared/pkg/models"
	"jalanyuu-geo-service/internal/services"
	"jalanyuu-shared/pkg/utils"
)

type GeoHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

type CheckGeofenceRequest struct {
	Latitude           float64 `json:"latitude" binding:"required" example:"-6.1754"`
	Longitude          float64 `json:"longitude" binding:"required" example:"106.8272"`
	NearbyRadiusMeters float64 `json:"nearby_radius_meters" example:"5000"`
}

type GeofenceRequest struct {
	DestinationID *uint             `json:"destination_id" example:"1"`
	Name          string            `json:"name" binding:"required,min=2,max=160" example:"Area Wisata Monas"`
	FenceType     string            `json:"fence_type" binding:"required,oneof=circle polygon" example:"circle"`
	ZoneCategory  string            `json:"zone_category" example:"destination_area"`
	CenterLat     float64           `json:"center_lat" example:"-6.1754"`
	CenterLng     float64           `json:"center_lng" example:"106.8272"`
	RadiusMeters  float64           `json:"radius_meters" example:"500"`
	PolygonCoords []models.GeoPoint `json:"polygon_coords"`
	IsActive      *bool             `json:"is_active" example:"true"`
	NotifyOnEnter *bool             `json:"notify_on_enter" example:"true"`
	NotifyMessage string            `json:"notify_message" example:"Selamat datang di kawasan Monas!"`
}

// ForwardGeocode godoc
// @Summary      Forward Geocoding (Alamat ke Koordinat)
// @Description  Mengubah nama tempat atau alamat menjadi koordinat latitude/longitude beserta detail administratif (Google Geocoding / OSM Nominatim)
// @Tags         Geo
// @Produce      json
// @Param        q       query     string  true   "Alamat atau nama tempat"
// @Param        region  query     string  false  "Kode negara (default: id)" default(id)
// @Success      200     {object}  utils.APIResponse
// @Failure      400     {object}  utils.APIResponse
// @Router       /geo/geocode [get]
func (h *GeoHandler) ForwardGeocode(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		utils.Error(c, http.StatusBadRequest, "Query parameter 'q' is required", "")
		return
	}
	region := strings.TrimSpace(c.DefaultQuery("region", "id"))

	results, err := services.ForwardGeocode(c.Request.Context(), h.Cfg.GoogleGeocodingAPIKey, q, region)
	if err != nil {
		utils.Error(c, http.StatusBadGateway, "Geocoding failed", err.Error())
		return
	}

	utils.Success(c, "Geocoding results retrieved", results)
}

// ReverseGeocode godoc
// @Summary      Reverse Geocoding (Koordinat ke Alamat)
// @Description  Mengubah koordinat latitude/longitude menjadi alamat lengkap, kota, provinsi, serta mencocokkan destinasi terdekat di database
// @Tags         Geo
// @Produce      json
// @Param        lat  query     number  true  "Latitude"
// @Param        lng  query     number  true  "Longitude"
// @Success      200  {object}  utils.APIResponse
// @Failure      400  {object}  utils.APIResponse
// @Router       /geo/reverse [get]
func (h *GeoHandler) ReverseGeocode(c *gin.Context) {
	latStr := c.Query("lat")
	lngStr := c.Query("lng")
	lat, errLat := strconv.ParseFloat(latStr, 64)
	lng, errLng := strconv.ParseFloat(lngStr, 64)
	if errLat != nil || errLng != nil {
		utils.Error(c, http.StatusBadRequest, "Valid 'lat' and 'lng' query parameters are required", "")
		return
	}

	res, err := services.ReverseGeocode(c.Request.Context(), h.Cfg.GoogleGeocodingAPIKey, lat, lng)
	if err != nil {
		utils.Error(c, http.StatusBadGateway, "Reverse geocoding failed", err.Error())
		return
	}

	// Also find nearest approved destination within 5 km
	var destinations []models.Destination
	_ = h.DB.Preload("Category").Where("status = ?", models.StatusApproved).Find(&destinations).Error
	var nearest *models.Destination
	minDist := 5.0
	for i := range destinations {
		d := utils.HaversineKm(lat, lng, destinations[i].Latitude, destinations[i].Longitude)
		if d <= minDist {
			minDist = d
			nearest = &destinations[i]
		}
	}

	payload := gin.H{
		"geocode": res,
	}
	if nearest != nil {
		payload["nearest_destination"] = gin.H{
			"destination": nearest,
			"distance_km": minDist,
		}
	}

	utils.Success(c, "Reverse geocoding retrieved", payload)
}

// ListGeofences godoc
// @Summary      Daftar data Geofence
// @Description  Mengambil daftar batas area geofencing (lingkaran atau poligon) untuk destinasi atau zona wisata
// @Tags         Geofencing
// @Produce      json
// @Param        destination_id  query     int     false  "Filter ID Destinasi"
// @Param        zone_category   query     string  false  "Filter kategori zona"
// @Param        is_active       query     bool    false  "Filter status aktif"
// @Success      200             {object}  utils.APIResponse
// @Router       /geofences [get]
func (h *GeoHandler) ListGeofences(c *gin.Context) {
	query := h.DB.Preload("Destination.Category")
	if destID := strings.TrimSpace(c.Query("destination_id")); destID != "" {
		query = query.Where("destination_id = ?", destID)
	}
	if zCat := strings.TrimSpace(c.Query("zone_category")); zCat != "" {
		query = query.Where("zone_category = ?", zCat)
	}
	if activeStr := c.Query("is_active"); activeStr != "" {
		if active, err := strconv.ParseBool(activeStr); err == nil {
			query = query.Where("is_active = ?", active)
		}
	}

	var fences []models.Geofence
	if err := query.Order("id desc").Find(&fences).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to list geofences", err.Error())
		return
	}

	utils.Success(c, "Geofences retrieved", fences)
}

// GetGeofence godoc
// @Summary      Detail Geofence
// @Description  Mengambil detail satu geofence berdasarkan ID
// @Tags         Geofencing
// @Produce      json
// @Param        id   path      int  true  "ID Geofence"
// @Success      200  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Router       /geofences/{id} [get]
func (h *GeoHandler) GetGeofence(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid geofence ID", err.Error())
		return
	}

	var fence models.Geofence
	if err := h.DB.Preload("Destination.Category").First(&fence, id).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Geofence not found", err.Error())
		return
	}

	utils.Success(c, "Geofence retrieved", fence)
}

// CheckGeofence godoc
// @Summary      Baca & cek posisi terhadap Geofence
// @Description  Memeriksa apakah koordinat pengguna berada di dalam geofence aktif atau di sekitarnya, serta mencatat event masuk jika pengguna login
// @Tags         Geofencing
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CheckGeofenceRequest  true  "Koordinat pengguna saat ini"
// @Success      200   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Router       /geofences/check [post]
func (h *GeoHandler) CheckGeofence(c *gin.Context) {
	var req CheckGeofenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	var userIDPtr *uint
	if uidVal, exists := c.Get(middleware.ContextUserIDKey); exists {
		if uid, ok := uidVal.(uint); ok && uid > 0 {
			userIDPtr = &uid
		}
	}

	summary, err := services.EvaluateAndRecordGeofences(h.DB, userIDPtr, req.Latitude, req.Longitude, req.NearbyRadiusMeters)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to evaluate geofences", err.Error())
		return
	}

	utils.Success(c, "Geofence check completed", summary)
}

// ListMyGeofenceEvents godoc
// @Summary      Riwayat event Geofence saya
// @Description  Menampilkan riwayat pembacaan geofence (masuk area) untuk pengguna yang sedang login
// @Tags         Geofencing
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  utils.APIResponse
// @Router       /geofences/events/me [get]
func (h *GeoHandler) ListMyGeofenceEvents(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	var events []models.GeofenceEvent
	if err := h.DB.Preload("Geofence").Where("user_id = ?", userID).Order("recorded_at desc").Limit(50).Find(&events).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to list geofence events", err.Error())
		return
	}
	utils.Success(c, "Geofence events retrieved", events)
}

// CreateGeofence godoc
// @Summary      Buat Geofence baru (Owner / Admin)
// @Description  Membuat batas geofence bertipe circle (radius_meters) atau polygon (polygon_coords)
// @Tags         Geofencing
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      GeofenceRequest  true  "Data geofence"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Failure      403   {object}  utils.APIResponse
// @Router       /owner/geofences [post]
func (h *GeoHandler) CreateGeofence(c *gin.Context) {
	var req GeofenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	if !h.authorizeGeofenceDestination(c, req.DestinationID) {
		return
	}

	centerLat, centerLng := req.CenterLat, req.CenterLng
	if req.FenceType == models.FenceTypeCircle {
		if req.RadiusMeters <= 0 {
			utils.Error(c, http.StatusBadRequest, "radius_meters must be > 0 for circle geofence", "")
			return
		}
	} else if req.FenceType == models.FenceTypePolygon {
		if len(req.PolygonCoords) < 3 {
			utils.Error(c, http.StatusBadRequest, "polygon_coords must contain at least 3 points", "")
			return
		}
		if centerLat == 0 && centerLng == 0 {
			centerLat, centerLng = services.ComputePolygonCentroid(req.PolygonCoords)
		}
	}

	zoneCat := strings.TrimSpace(req.ZoneCategory)
	if zoneCat == "" {
		zoneCat = "destination_area"
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	notifyOnEnter := true
	if req.NotifyOnEnter != nil {
		notifyOnEnter = *req.NotifyOnEnter
	}

	fence := models.Geofence{
		DestinationID: req.DestinationID,
		Name:          strings.TrimSpace(req.Name),
		FenceType:     req.FenceType,
		ZoneCategory:  zoneCat,
		CenterLat:     centerLat,
		CenterLng:     centerLng,
		RadiusMeters:  req.RadiusMeters,
		PolygonCoords: req.PolygonCoords,
		IsActive:      isActive,
		NotifyOnEnter: notifyOnEnter,
		NotifyMessage: strings.TrimSpace(req.NotifyMessage),
	}

	if err := h.DB.Create(&fence).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to create geofence", err.Error())
		return
	}

	utils.Created(c, "Geofence created", fence)
}

// UpdateGeofence godoc
// @Summary      Perbarui Geofence (Owner / Admin)
// @Description  Memperbarui konfigurasi geofence
// @Tags         Geofencing
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int              true  "ID Geofence"
// @Param        body  body      GeofenceRequest  true  "Data geofence"
// @Success      200   {object}  utils.APIResponse
// @Failure      403   {object}  utils.APIResponse
// @Failure      404   {object}  utils.APIResponse
// @Router       /owner/geofences/{id} [put]
func (h *GeoHandler) UpdateGeofence(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid geofence ID", err.Error())
		return
	}

	var fence models.Geofence
	if err := h.DB.First(&fence, id).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Geofence not found", err.Error())
		return
	}

	if !h.authorizeGeofenceDestination(c, fence.DestinationID) {
		return
	}

	var req GeofenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	if !h.authorizeGeofenceDestination(c, req.DestinationID) {
		return
	}

	fence.DestinationID = req.DestinationID
	fence.Name = strings.TrimSpace(req.Name)
	fence.FenceType = req.FenceType
	if req.ZoneCategory != "" {
		fence.ZoneCategory = strings.TrimSpace(req.ZoneCategory)
	}
	fence.CenterLat = req.CenterLat
	fence.CenterLng = req.CenterLng
	fence.RadiusMeters = req.RadiusMeters
	fence.PolygonCoords = req.PolygonCoords
	if req.FenceType == models.FenceTypePolygon && len(req.PolygonCoords) >= 3 && fence.CenterLat == 0 && fence.CenterLng == 0 {
		fence.CenterLat, fence.CenterLng = services.ComputePolygonCentroid(req.PolygonCoords)
	}
	if req.IsActive != nil {
		fence.IsActive = *req.IsActive
	}
	if req.NotifyOnEnter != nil {
		fence.NotifyOnEnter = *req.NotifyOnEnter
	}
	fence.NotifyMessage = strings.TrimSpace(req.NotifyMessage)

	if err := h.DB.Save(&fence).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to update geofence", err.Error())
		return
	}

	utils.Success(c, "Geofence updated", fence)
}

// DeleteGeofence godoc
// @Summary      Hapus Geofence (Owner / Admin)
// @Description  Menghapus data geofence berdasarkan ID
// @Tags         Geofencing
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "ID Geofence"
// @Success      200  {object}  utils.APIResponse
// @Failure      403  {object}  utils.APIResponse
// @Router       /owner/geofences/{id} [delete]
func (h *GeoHandler) DeleteGeofence(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid geofence ID", err.Error())
		return
	}

	var fence models.Geofence
	if err := h.DB.First(&fence, id).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Geofence not found", err.Error())
		return
	}

	if !h.authorizeGeofenceDestination(c, fence.DestinationID) {
		return
	}

	if err := h.DB.Delete(&fence).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to delete geofence", err.Error())
		return
	}

	utils.Success(c, "Geofence deleted", nil)
}

func (h *GeoHandler) authorizeGeofenceDestination(c *gin.Context, destID *uint) bool {
	role, _ := c.Get(middleware.ContextRoleKey)
	if role == models.RoleAdmin {
		return true
	}
	if destID == nil {
		utils.Error(c, http.StatusForbidden, "Forbidden", "only Admin can manage global geofences without a destination_id")
		return false
	}

	var dest models.Destination
	if err := h.DB.First(&dest, *destID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return false
	}

	userID := c.GetUint(middleware.ContextUserIDKey)
	if dest.OwnerID == nil || *dest.OwnerID != userID {
		utils.Error(c, http.StatusForbidden, "Forbidden", "you do not own this destination")
		return false
	}
	return true
}
