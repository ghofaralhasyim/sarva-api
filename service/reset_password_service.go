package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"sarvaapi/model"
	"sarvaapi/repository"
)

type ForgotPasswordService struct {
	admin  *repository.AdminRepository
	resets *repository.PasswordResetRepository
	mailer *Mailer

	FrontendResetURL string        // e.g. https://your-frontend.com/reset-password
	TokenTTL         time.Duration // e.g. 30 * time.Minute
}

func NewForgotPasswordService(
	admin *repository.AdminRepository,
	resets *repository.PasswordResetRepository,
	mailer *Mailer,
	frontendResetURL string,
) *ForgotPasswordService {
	return &ForgotPasswordService{
		admin:            admin,
		resets:           resets,
		mailer:           mailer,
		FrontendResetURL: strings.TrimRight(frontendResetURL, "/"),
		TokenTTL:         30 * time.Minute,
	}
}

func (s *ForgotPasswordService) RequestReset(email, ip, userAgent string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil // don't reveal anything
	}

	u, err := s.admin.GetByEmail(email)
	if err != nil {
		// IMPORTANT: always return nil to avoid leaking if email exists
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		// log server side, but do not return details to client
		return err
	}

	// optional: invalidate old tokens for this user
	_ = s.resets.InvalidateAllForUser(u.ID, time.Now())

	rawToken, tokenHash := generateResetToken()

	expiresAt := time.Now().Add(s.TokenTTL)

	// store hashed token
	if err := s.resets.Create(&model.PasswordResetToken{
		UserID:      u.ID,
		TokenHash:   tokenHash,
		ExpiresAt:   expiresAt,
		RequestedIP: ip,
		UserAgent:   userAgent,
	}); err != nil {
		return err
	}

	fmt.Println("========>", rawToken)
	resetLink := fmt.Sprintf("%s?token=%s", s.FrontendResetURL, rawToken)

	subject := "Reset your password"
	body := fmt.Sprintf(`
		<p>We received a request to reset your password.</p>
		<p><a href="%s">Click here to reset your password</a></p>
		<p>This link will expire in %d minutes.</p>
		<p>If you didn’t request this, you can ignore this email.</p>
	`, resetLink, int(s.TokenTTL.Minutes()))

	// Send email (if it fails, you might still want to return nil to avoid info leaks;
	// but operationally it's better to return err so you can monitor mail failures)
	return s.mailer.Send(u.Email, subject, body)
}

func (s *ForgotPasswordService) VerifyToken(rawToken string) (bool, error) {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return false, nil
	}

	hash := hashToken(rawToken)
	_, err := s.resets.FindValidByHash(hash, time.Now())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *ForgotPasswordService) ResetPassword(rawToken, newPassword string) error {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return errors.New("invalid token")
	}
	if len(newPassword) < 8 {
		return errors.New("password must be at least 8 characters")
	}

	hash := hashToken(rawToken)

	t, err := s.resets.FindValidByHash(hash, time.Now())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("invalid or expired token")
		}
		return err
	}

	// hash password
	pwHashBytes, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// update user password + mark token used
	now := time.Now()
	if err := s.admin.UpdatePasswordHash(t.UserID, string(pwHashBytes)); err != nil {
		return err
	}

	// mark used (and optionally invalidate others)
	if err := s.resets.MarkUsed(t.ID, now); err != nil {
		return err
	}
	_ = s.resets.InvalidateAllForUser(t.UserID, now)

	return nil
}

// ---- helpers ----

func generateResetToken() (rawToken string, tokenHash string) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)

	// URL-safe token for link
	rawToken = base64.RawURLEncoding.EncodeToString(b)

	// store hash in DB
	tokenHash = hashToken(rawToken)
	return
}

func hashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}
