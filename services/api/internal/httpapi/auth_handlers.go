package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"

	"erkek/api/internal/auth"
	mailer "erkek/api/internal/mail"
	"erkek/api/internal/store"
)

const (
	verifyTokenTTL = 48 * time.Hour
	resetTokenTTL  = time.Hour
)

type authResponse struct {
	AccessToken           string     `json:"accessToken"`
	AccessTokenExpiresAt  time.Time  `json:"accessTokenExpiresAt"`
	RefreshToken          string     `json:"refreshToken"`
	RefreshTokenExpiresAt time.Time  `json:"refreshTokenExpiresAt"`
	User                  store.User `json:"user"`
}

func sessionMeta(c *gin.Context) store.SessionMeta {
	return store.SessionMeta{UserAgent: c.Request.UserAgent(), IP: c.ClientIP()}
}

// respondTokens signs an access token for the session and writes the auth response.
func (s *Server) respondTokens(c *gin.Context, status int, u store.User, sess store.Session, refresh string) {
	access, exp, err := s.tokens.Issue(u.ID, u.Role, sess.ID)
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(status, authResponse{
		AccessToken: access, AccessTokenExpiresAt: exp,
		RefreshToken: refresh, RefreshTokenExpiresAt: sess.ExpiresAt,
		User: u,
	})
}

// issue starts a new session (one per sign-in / device) and returns the token pair.
func (s *Server) issue(c *gin.Context, status int, u store.User) {
	refresh, hash, err := auth.RandomToken(32)
	if err != nil {
		s.storeErr(c, err)
		return
	}
	sess, err := s.store.CreateSession(c.Request.Context(), u.ID, hash, sessionMeta(c), s.cfg.RefreshTTL)
	if err != nil {
		s.storeErr(c, err)
		return
	}
	s.respondTokens(c, status, u, sess, refresh)
}

type refreshReq struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

func (s *Server) refresh(c *gin.Context) {
	var req refreshReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "refreshToken is required")
		return
	}
	next, nextHash, err := auth.RandomToken(32)
	if err != nil {
		s.storeErr(c, err)
		return
	}
	sess, u, err := s.store.RotateRefreshToken(c.Request.Context(), auth.HashToken(req.RefreshToken), nextHash, sessionMeta(c), s.cfg.RefreshTTL)
	switch {
	case errors.Is(err, store.ErrTokenReused):
		s.log.Warn("refresh token reuse detected, session revoked", "ip", c.ClientIP())
		fail(c, http.StatusUnauthorized, "session revoked, please sign in again")
		return
	case errors.Is(err, store.ErrNotFound):
		fail(c, http.StatusUnauthorized, "invalid or expired refresh token")
		return
	case err != nil:
		s.storeErr(c, err)
		return
	}
	s.respondTokens(c, http.StatusOK, u, sess, next)
}

func (s *Server) logout(c *gin.Context) {
	err := s.store.RevokeSession(c.Request.Context(), c.GetString(ctxUserID), c.GetString(ctxSessionID))
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type registerReq struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required"`
	Name     string `json:"name" binding:"max=100"`
	Username string `json:"username" binding:"max=15"`
}

func (s *Server) register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "valid email and password are required")
		return
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		fail(c, http.StatusBadRequest, "invalid email")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	u, err := s.store.CreateUser(c.Request.Context(), req.Email, req.Name, req.Username, hash, "user")
	if errors.Is(err, store.ErrConflict) {
		fail(c, http.StatusConflict, "email is already registered")
		return
	}
	if err != nil {
		s.storeErr(c, err)
		return
	}
	s.sendVerification(c.Request.Context(), u)
	s.issue(c, http.StatusCreated, u)
}

func (s *Server) sendVerification(ctx context.Context, u store.User) {
	tok, hash, err := auth.RandomToken(32)
	if err == nil {
		err = s.store.CreateEmailToken(ctx, u.ID, "verify", hash, verifyTokenTTL)
	}
	if err != nil {
		s.log.Error("create verify token", "err", err)
		return
	}
	link := s.cfg.PublicURL + "/verify-email?token=" + url.QueryEscape(tok)
	s.sendMailAsync(mailer.VerifyEmail(u.Email, link))
}

type loginReq struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (s *Server) login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "email and password are required")
		return
	}
	u, err := s.store.UserByEmail(c.Request.Context(), req.Email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.storeErr(c, err)
		return
	}
	if err != nil || !auth.CheckPassword(u.PasswordHash, req.Password) {
		fail(c, http.StatusUnauthorized, "invalid email or password")
		return
	}
	s.issue(c, http.StatusOK, u)
}

type tokenReq struct {
	Token string `json:"token" binding:"required"`
}

func (s *Server) verifyEmail(c *gin.Context) {
	var req tokenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "token is required")
		return
	}
	userID, err := s.store.ConsumeEmailToken(c.Request.Context(), "verify", auth.HashToken(req.Token))
	if errors.Is(err, store.ErrNotFound) {
		fail(c, http.StatusBadRequest, "link is invalid or expired")
		return
	}
	if err != nil {
		s.storeErr(c, err)
		return
	}
	if err := s.store.MarkEmailVerified(c.Request.Context(), userID); err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "verified"})
}

func (s *Server) resendVerification(c *gin.Context) {
	u, err := s.store.UserByID(c.Request.Context(), c.GetString(ctxUserID))
	if err != nil {
		s.storeErr(c, err)
		return
	}
	if u.EmailVerifiedAt == nil {
		s.sendVerification(c.Request.Context(), u)
	}
	c.Status(http.StatusAccepted)
}

type forgotReq struct {
	Email string `json:"email" binding:"required"`
}

func (s *Server) forgotPassword(c *gin.Context) {
	var req forgotReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "email is required")
		return
	}
	// Always 202: do not reveal which emails are registered.
	defer c.Status(http.StatusAccepted)

	u, err := s.store.UserByEmail(c.Request.Context(), req.Email)
	if err != nil {
		return
	}
	tok, hash, err := auth.RandomToken(32)
	if err == nil {
		err = s.store.CreateEmailToken(c.Request.Context(), u.ID, "reset", hash, resetTokenTTL)
	}
	if err != nil {
		s.log.Error("create reset token", "err", err)
		return
	}
	link := s.cfg.PublicURL + "/reset-password?token=" + url.QueryEscape(tok)
	s.sendMailAsync(mailer.ResetPassword(u.Email, link))
}

type resetReq struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (s *Server) resetPassword(c *gin.Context) {
	var req resetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "token and password are required")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	userID, err := s.store.ConsumeEmailToken(c.Request.Context(), "reset", auth.HashToken(req.Token))
	if errors.Is(err, store.ErrNotFound) {
		fail(c, http.StatusBadRequest, "link is invalid or expired")
		return
	}
	if err != nil {
		s.storeErr(c, err)
		return
	}
	if err := s.store.SetPassword(c.Request.Context(), userID, hash); err != nil {
		s.storeErr(c, err)
		return
	}
	// Reaching the reset link proves mailbox ownership.
	_ = s.store.MarkEmailVerified(c.Request.Context(), userID)
	// Whoever knew the old password may still hold sessions: sign out everywhere.
	if _, err := s.store.RevokeUserSessions(c.Request.Context(), userID, ""); err != nil {
		s.log.Error("revoke sessions after reset", "err", err)
	}
	if u, err := s.store.UserByID(c.Request.Context(), userID); err == nil {
		s.notifyTelegramAsync(u.TelegramChatID, "🔐 Your password was reset. If it wasn't you, contact support immediately.")
	}
	c.JSON(http.StatusOK, gin.H{"status": "password updated"})
}
