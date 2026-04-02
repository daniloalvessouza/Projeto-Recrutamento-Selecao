package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/smtp"
	"regexp"
	"strings"
	"time"

	"recrutamento-backend/internal/config"
	"recrutamento-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var emailRegex = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
var passwordHasLetterRegex = regexp.MustCompile(`[A-Za-z]`)
var passwordHasNumberRegex = regexp.MustCompile(`\d`)

type AuthHandler struct {
	db                     *gorm.DB
	jwtSecret              string
	cookieName             string
	cookieSecure           bool
	smtpHost               string
	smtpPort               string
	smtpUser               string
	smtpPass               string
	smtpFrom               string
	verificationCodeTTL    time.Duration
	emailVerificationDebug bool
}

type authRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role"`
}

type emailVerificationRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

type resendVerificationRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type forgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type resetPasswordRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Code        string `json:"code" binding:"required,len=6"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}

type registerResponse struct {
	Message   string `json:"message"`
	Email     string `json:"email"`
	DebugCode string `json:"debugCode,omitempty"`
}

func NewAuthHandler(db *gorm.DB, env config.Env) AuthHandler {
	verificationTTL := time.Duration(env.EmailVerificationCodeTTLMinutes) * time.Minute
	if verificationTTL <= 0 {
		verificationTTL = 10 * time.Minute
	}

	return AuthHandler{
		db:                     db,
		jwtSecret:              env.JWTSecret,
		cookieName:             env.CookieName,
		cookieSecure:           env.CookieSecure,
		smtpHost:               env.SMTPHost,
		smtpPort:               env.SMTPPort,
		smtpUser:               env.SMTPUser,
		smtpPass:               env.SMTPPass,
		smtpFrom:               env.SMTPFrom,
		verificationCodeTTL:    verificationTTL,
		emailVerificationDebug: env.EmailVerificationDebug,
	}
}

func (h AuthHandler) Register(ctx *gin.Context) {
	var request registerRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))
	request.Role = strings.TrimSpace(strings.ToLower(request.Role))
	if !emailRegex.MatchString(request.Email) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "e-mail inválido"})
		return
	}
	if !isPasswordValid(request.Password) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "senha inválida: use 6-64 caracteres com pelo menos uma letra e um número"})
		return
	}
	if request.Role == "" {
		request.Role = "candidate"
	}

	if request.Role != "candidate" && request.Role != "recruiter" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "tipo de conta inválido"})
		return
	}

	var existing models.User
	if err := h.db.Where("email = ?", request.Email).First(&existing).Error; err == nil {
		ctx.JSON(http.StatusConflict, gin.H{"error": "email já cadastrado"})
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao validar usuário"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao processar senha"})
		return
	}

	user := models.User{
		Email:         request.Email,
		Role:          request.Role,
		EmailVerified: false,
		PasswordHash:  string(hash),
	}

	if err := h.db.Create(&user).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao criar usuário"})
		return
	}

	verificationCode, err := generateVerificationCode()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar código de verificação"})
		return
	}

	if err := h.saveVerificationCode(user.ID, verificationCode); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao preparar verificação de e-mail"})
		return
	}

	if err := h.sendVerificationEmail(user.Email, verificationCode); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao enviar código de verificação por e-mail"})
		return
	}

	response := registerResponse{
		Message: "Conta criada. Enviamos um código para seu e-mail.",
		Email:   user.Email,
	}
	if h.emailVerificationDebug {
		response.DebugCode = verificationCode
	}

	ctx.JSON(http.StatusOK, response)
}

func (h AuthHandler) Login(ctx *gin.Context) {
	var request authRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))

	var user models.User
	if err := h.db.Where("email = ?", request.Email).First(&user).Error; err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "credenciais inválidas"})
		return
	}

	if !user.EmailVerified {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "e-mail ainda não verificado. Confirme o código enviado antes de fazer login"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "credenciais inválidas"})
		return
	}

	h.respondWithAuth(ctx, user)
}

func (h AuthHandler) VerifyEmail(ctx *gin.Context) {
	var request emailVerificationRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))
	request.Code = strings.TrimSpace(request.Code)

	var user models.User
	if err := h.db.Where("email = ?", request.Email).First(&user).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "usuário não encontrado"})
		return
	}

	if user.EmailVerified {
		ctx.JSON(http.StatusOK, gin.H{"message": "e-mail já verificado"})
		return
	}

	if user.EmailVerificationCodeHash == "" || user.EmailVerificationExpiresAt == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "não há código ativo para este e-mail"})
		return
	}

	if time.Now().After(*user.EmailVerificationExpiresAt) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "código expirado. Solicite um novo"})
		return
	}

	if hashVerificationCode(request.Code) != user.EmailVerificationCodeHash {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "código inválido"})
		return
	}

	if err := h.db.Model(&user).Updates(map[string]any{
		"email_verified":                  true,
		"email_verification_code_hash":    "",
		"email_verification_expires_at":   nil,
	}).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao confirmar e-mail"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "e-mail verificado com sucesso. Faça login para continuar"})
}

func (h AuthHandler) ResendVerificationCode(ctx *gin.Context) {
	var request resendVerificationRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))

	var user models.User
	if err := h.db.Where("email = ?", request.Email).First(&user).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "usuário não encontrado"})
		return
	}

	if user.EmailVerified {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "e-mail já verificado"})
		return
	}

	verificationCode, err := generateVerificationCode()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar código de verificação"})
		return
	}

	if err := h.saveVerificationCode(user.ID, verificationCode); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao preparar verificação de e-mail"})
		return
	}

	if err := h.sendVerificationEmail(user.Email, verificationCode); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao reenviar código por e-mail"})
		return
	}

	response := registerResponse{
		Message: "Código reenviado para seu e-mail.",
		Email:   user.Email,
	}
	if h.emailVerificationDebug {
		response.DebugCode = verificationCode
	}

	ctx.JSON(http.StatusOK, response)
}

func (h AuthHandler) ForgotPassword(ctx *gin.Context) {
	var request forgotPasswordRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))
	if !emailRegex.MatchString(request.Email) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "e-mail inválido"})
		return
	}

	response := registerResponse{
		Message: "Se o e-mail existir, enviaremos um código de recuperação.",
		Email:   request.Email,
	}

	var user models.User
	if err := h.db.Where("email = ?", request.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, response)
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao iniciar recuperação de senha"})
		return
	}

	resetCode, err := generateVerificationCode()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar código de recuperação"})
		return
	}

	if err := h.savePasswordResetCode(user.ID, resetCode); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao preparar recuperação de senha"})
		return
	}

	if err := h.sendPasswordResetEmail(user.Email, resetCode); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao enviar código de recuperação"})
		return
	}

	if h.emailVerificationDebug {
		response.DebugCode = resetCode
	}

	ctx.JSON(http.StatusOK, response)
}

func (h AuthHandler) ResetPassword(ctx *gin.Context) {
	var request resetPasswordRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))
	request.Code = strings.TrimSpace(request.Code)

	if !emailRegex.MatchString(request.Email) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "e-mail inválido"})
		return
	}

	if !isPasswordValid(request.NewPassword) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "senha inválida: use 6-64 caracteres com pelo menos uma letra e um número"})
		return
	}

	var user models.User
	if err := h.db.Where("email = ?", request.Email).First(&user).Error; err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "código inválido ou expirado"})
		return
	}

	if user.PasswordResetCodeHash == "" || user.PasswordResetExpiresAt == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "não há recuperação ativa para este e-mail"})
		return
	}

	if time.Now().After(*user.PasswordResetExpiresAt) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "código expirado. Solicite um novo"})
		return
	}

	if hashVerificationCode(request.Code) != user.PasswordResetCodeHash {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "código inválido ou expirado"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao processar senha"})
		return
	}

	if err := h.db.Model(&user).Updates(map[string]any{
		"password_hash":             string(hash),
		"password_reset_code_hash":  "",
		"password_reset_expires_at": nil,
	}).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao redefinir senha"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "senha redefinida com sucesso"})
}

func (h AuthHandler) Me(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "usuário não encontrado"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"user": sanitizeUser(user)})
}

func (h AuthHandler) Logout(ctx *gin.Context) {
	h.clearAuthCookie(ctx)
	ctx.JSON(http.StatusOK, gin.H{"message": "logout realizado com sucesso"})
}

func (h AuthHandler) respondWithAuth(ctx *gin.Context, user models.User) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(h.jwtSecret))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar token"})
		return
	}

	h.setAuthCookie(ctx, tokenString)

	ctx.JSON(http.StatusOK, gin.H{
		"user":  sanitizeUser(user),
	})
}

func (h AuthHandler) setAuthCookie(ctx *gin.Context, token string) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(h.cookieName, token, int((24 * time.Hour).Seconds()), "/", "", h.cookieSecure, true)
}

func (h AuthHandler) clearAuthCookie(ctx *gin.Context) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(h.cookieName, "", -1, "/", "", h.cookieSecure, true)
}

func sanitizeUser(user models.User) gin.H {
	return gin.H{
		"id":            user.ID,
		"email":         user.Email,
		"role":          user.Role,
		"emailVerified": user.EmailVerified,
		"fullName":      user.FullName,
		"createdAt":     user.CreatedAt,
	}
}

func generateVerificationCode() (string, error) {
	code := ""
	for index := 0; index < 6; index++ {
		number, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		code += fmt.Sprintf("%d", number.Int64())
	}

	return code, nil
}

func hashVerificationCode(code string) string {
	hash := sha256.Sum256([]byte(code))
	return hex.EncodeToString(hash[:])
}

func isPasswordValid(password string) bool {
	return len(password) >= 6 && len(password) <= 64 && passwordHasLetterRegex.MatchString(password) && passwordHasNumberRegex.MatchString(password)
}

func (h AuthHandler) saveVerificationCode(userID uint, code string) error {
	expiresAt := time.Now().Add(h.verificationCodeTTL)

	return h.db.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]any{
		"email_verification_code_hash":  hashVerificationCode(code),
		"email_verification_expires_at": expiresAt,
		"email_verified":                false,
	}).Error
}

func (h AuthHandler) sendVerificationEmail(email string, code string) error {
	if h.smtpHost == "" || h.smtpFrom == "" {
		slog.Info("email_verification_code_generated", "email", email, "code", code)
		return nil
	}

	address := fmt.Sprintf("%s:%s", h.smtpHost, h.smtpPort)
	message := strings.Join([]string{
		fmt.Sprintf("From: %s", h.smtpFrom),
		fmt.Sprintf("To: %s", email),
		"Subject: Código de verificação - Recrutamento & Seleção",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		fmt.Sprintf("Seu código de verificação é: %s", code),
		fmt.Sprintf("Ele expira em %d minutos.", int(h.verificationCodeTTL.Minutes())),
	}, "\r\n")

	if h.smtpUser != "" {
		auth := smtp.PlainAuth("", h.smtpUser, h.smtpPass, h.smtpHost)
		return smtp.SendMail(address, auth, h.smtpFrom, []string{email}, []byte(message))
	}

	return smtp.SendMail(address, nil, h.smtpFrom, []string{email}, []byte(message))
}

func (h AuthHandler) savePasswordResetCode(userID uint, code string) error {
	expiresAt := time.Now().Add(h.verificationCodeTTL)

	return h.db.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]any{
		"password_reset_code_hash":  hashVerificationCode(code),
		"password_reset_expires_at": expiresAt,
	}).Error
}

func (h AuthHandler) sendPasswordResetEmail(email string, code string) error {
	if h.smtpHost == "" || h.smtpFrom == "" {
		slog.Info("password_reset_code_generated", "email", email, "code", code)
		return nil
	}

	address := fmt.Sprintf("%s:%s", h.smtpHost, h.smtpPort)
	message := strings.Join([]string{
		fmt.Sprintf("From: %s", h.smtpFrom),
		fmt.Sprintf("To: %s", email),
		"Subject: Código de recuperação de senha - Recrutamento & Seleção",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		fmt.Sprintf("Seu código de recuperação é: %s", code),
		fmt.Sprintf("Ele expira em %d minutos.", int(h.verificationCodeTTL.Minutes())),
	}, "\r\n")

	if h.smtpUser != "" {
		auth := smtp.PlainAuth("", h.smtpUser, h.smtpPass, h.smtpHost)
		return smtp.SendMail(address, auth, h.smtpFrom, []string{email}, []byte(message))
	}

	return smtp.SendMail(address, nil, h.smtpFrom, []string{email}, []byte(message))
}

func getUserIDFromContext(ctx *gin.Context) uint {
	userID, _ := ctx.Get("userID")
	return userID.(uint)
}