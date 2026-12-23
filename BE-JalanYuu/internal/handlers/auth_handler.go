package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"jalanyuu-be/internal/config"
	"jalanyuu-be/internal/middleware"
	"jalanyuu-be/internal/models"
	"jalanyuu-be/internal/services"
	"jalanyuu-be/internal/utils"
)

type AuthHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

type RegisterRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=120" example:"Budi Santoso"`
	Email       string `json:"email" binding:"required,email" example:"budi@example.com"`
	Password    string `json:"password" binding:"required,min=8,max=72" example:"Rahasia123!"`
	Preferences string `json:"preferences" example:"alam,kuliner"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"budi@example.com"`
	Password string `json:"password" binding:"required" example:"Rahasia123!"`
}

type UpdatePreferencesRequest struct {
	Preferences string `json:"preferences" binding:"required" example:"alam,kuliner,spot-foto"`
}

// Register godoc
// @Summary      Daftar akun baru
// @Description  Mendaftarkan akun pengguna baru (default role: user, level: 1 NewBee)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      RegisterRequest  true  "Data registrasi"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Failure      409   {object}  utils.APIResponse
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	var existing models.User
	if err := h.DB.Where("email = ?", email).First(&existing).Error; err == nil {
		utils.Error(c, http.StatusConflict, "Email already registered", "please use another email or login")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to hash password", err.Error())
		return
	}

	user := models.User{
		Name:         strings.TrimSpace(req.Name),
		Email:        email,
		PasswordHash: string(hash),
		Role:         models.RoleUser,
		Level:        models.LevelNewBee,
		LevelName:    models.LevelNames[models.LevelNewBee],
		Preferences:  strings.TrimSpace(req.Preferences),
	}

	if err := h.DB.Create(&user).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to create user", err.Error())
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Email, user.Role, h.Cfg.JWTSecret, h.Cfg.JWTExpiryHours)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to generate token", err.Error())
		return
	}

	utils.Created(c, "Registration successful", gin.H{
		"token": token,
		"user":  user,
	})
}

// Login godoc
// @Summary      Masuk akun
// @Description  Autentikasi pengguna dan mengembalikan JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      LoginRequest  true  "Kredensial login"
// @Success      200   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Failure      401   {object}  utils.APIResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	var user models.User
	if err := h.DB.Where("email = ?", email).First(&user).Error; err != nil {
		utils.Error(c, http.StatusUnauthorized, "Invalid credentials", "email or password is incorrect")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		utils.Error(c, http.StatusUnauthorized, "Invalid credentials", "email or password is incorrect")
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Email, user.Role, h.Cfg.JWTSecret, h.Cfg.JWTExpiryHours)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to generate token", err.Error())
		return
	}

	utils.Success(c, "Login successful", gin.H{
		"token": token,
		"user":  user,
	})
}

// GetProfile godoc
// @Summary      Profil & progres level pengguna
// @Description  Menampilkan data akun dan progres menuju level berikutnya (NewBee -> Traveler)
// @Tags         Auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  utils.APIResponse
// @Failure      401  {object}  utils.APIResponse
// @Router       /auth/me [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)

	var user models.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found", err.Error())
		return
	}

	progress, err := services.RecalculateUserLevel(h.DB, userID)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to calculate level progress", err.Error())
		return
	}

	// Refresh user after potential level update
	_ = h.DB.First(&user, userID).Error

	utils.Success(c, "Profile retrieved", gin.H{
		"user":           user,
		"level_progress": progress,
	})
}

// UpdatePreferences godoc
// @Summary      Perbarui minat kategori pengguna
// @Description  Menyimpan preferensi kategori (comma-separated slugs) untuk personalisasi Top 10 Rekomendasi
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      UpdatePreferencesRequest  true  "Preferensi kategori"
// @Success      200   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Router       /auth/preferences [put]
func (h *AuthHandler) UpdatePreferences(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	var req UpdatePreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	if err := h.DB.Model(&models.User{}).Where("id = ?", userID).Update("preferences", strings.TrimSpace(req.Preferences)).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to update preferences", err.Error())
		return
	}

	utils.Success(c, "Preferences updated", gin.H{"preferences": req.Preferences})
}
