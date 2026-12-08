package httpapi

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erkek/api/internal/auth"
	"erkek/api/internal/store"
)

const telegramCodeTTL = 15 * time.Minute

func (s *Server) getMe(c *gin.Context) {
	u, err := s.store.UserByID(c.Request.Context(), c.GetString(ctxUserID))
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

type updateMeReq struct {
	Name     *string `json:"name" binding:"omitempty,max=50"`
	Username *string `json:"username" binding:"omitempty,max=15"`
	Bio      *string `json:"bio" binding:"omitempty,max=160"`
	Location *string `json:"location" binding:"omitempty,max=30"`
	Website  *string `json:"website" binding:"omitempty,max=100"`
}

func (s *Server) updateMe(c *gin.Context) {
	var req updateMeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid body: name ≤ 50, username ≤ 15, bio ≤ 160, location ≤ 30, website ≤ 100 characters")
		return
	}
	if req.Website != nil {
		w, ok := normalizeWebsite(*req.Website)
		if !ok {
			fail(c, http.StatusBadRequest, "website must be an http(s) link")
			return
		}
		req.Website = &w
	}
	u, err := s.store.UpdateProfile(c.Request.Context(), c.GetString(ctxUserID), store.ProfilePatch{
		Name: req.Name, Username: req.Username, Bio: req.Bio, Location: req.Location, Website: req.Website,
	})
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

// normalizeWebsite accepts "example.com" or a full http(s) URL; "" clears the field.
func normalizeWebsite(w string) (string, bool) {
	w = strings.TrimSpace(w)
	if w == "" {
		return "", true
	}
	if !strings.Contains(w, "://") {
		w = "https://" + w
	}
	u, err := url.Parse(w)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !strings.Contains(u.Host, ".") {
		return "", false
	}
	return u.String(), true
}

type changePasswordReq struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required"`
}

func (s *Server) changePassword(c *gin.Context) {
	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "currentPassword and newPassword are required")
		return
	}
	u, err := s.store.UserByID(c.Request.Context(), c.GetString(ctxUserID))
	if err != nil {
		s.storeErr(c, err)
		return
	}
	if !auth.CheckPassword(u.PasswordHash, req.CurrentPassword) {
		fail(c, http.StatusBadRequest, "current password is wrong")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SetPassword(c.Request.Context(), u.ID, hash); err != nil {
		s.storeErr(c, err)
		return
	}
	// Keep this device signed in, sign out all the others.
	if _, err := s.store.RevokeUserSessions(c.Request.Context(), u.ID, c.GetString(ctxSessionID)); err != nil {
		s.log.Error("revoke sessions after password change", "err", err)
	}
	s.notifyTelegramAsync(u.TelegramChatID, "🔐 Your password was changed. Other devices were signed out.")
	c.JSON(http.StatusOK, gin.H{"status": "password updated"})
}

// createTelegramLink issues a one-time code; the user opens t.me/<bot>?start=<code>.
func (s *Server) createTelegramLink(c *gin.Context) {
	b := make([]byte, 10)
	if _, err := rand.Read(b); err != nil {
		s.storeErr(c, err)
		return
	}
	code := strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b))
	if err := s.store.CreateTelegramLinkCode(c.Request.Context(), c.GetString(ctxUserID), code, telegramCodeTTL); err != nil {
		s.storeErr(c, err)
		return
	}
	resp := gin.H{"code": code, "expiresIn": int(telegramCodeTTL.Seconds())}
	if s.cfg.TelegramBotUsername != "" {
		resp["url"] = "https://t.me/" + s.cfg.TelegramBotUsername + "?start=" + code
	}
	c.JSON(http.StatusOK, resp)
}

func (s *Server) unlinkTelegram(c *gin.Context) {
	if err := s.store.UnlinkTelegram(c.Request.Context(), c.GetString(ctxUserID)); err != nil {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- sessions ----

func (s *Server) listSessions(c *gin.Context) {
	list, err := s.store.ListSessions(c.Request.Context(), c.GetString(ctxUserID), c.GetString(ctxSessionID))
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (s *Server) revokeSession(c *gin.Context) {
	if err := s.store.RevokeSession(c.Request.Context(), c.GetString(ctxUserID), c.Param("id")); err != nil {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) revokeOtherSessions(c *gin.Context) {
	if _, err := s.store.RevokeUserSessions(c.Request.Context(), c.GetString(ctxUserID), c.GetString(ctxSessionID)); err != nil {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- notes ----

type noteReq struct {
	Title string `json:"title" binding:"required,max=200"`
	Body  string `json:"body" binding:"max=10000"`
}

func (s *Server) listNotes(c *gin.Context) {
	limit, err := strconv.ParseInt(c.DefaultQuery("limit", "100"), 10, 32)
	if err != nil || limit < 1 || limit > 500 {
		limit = 100
	}
	notes, err := s.store.ListNotes(c.Request.Context(), c.GetString(ctxUserID), int32(limit))
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, notes)
}

func (s *Server) createNote(c *gin.Context) {
	var req noteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "title is required (max 200), body max 10000")
		return
	}
	n, err := s.store.CreateNote(c.Request.Context(), c.GetString(ctxUserID), strings.TrimSpace(req.Title), req.Body)
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, n)
}

func (s *Server) updateNote(c *gin.Context) {
	var req noteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "title is required (max 200), body max 10000")
		return
	}
	n, err := s.store.UpdateNote(c.Request.Context(), c.GetString(ctxUserID), c.Param("id"), strings.TrimSpace(req.Title), req.Body)
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, n)
}

func (s *Server) deleteNote(c *gin.Context) {
	err := s.store.DeleteNote(c.Request.Context(), c.GetString(ctxUserID), c.Param("id"))
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- internal (bot) ----

type telegramLinkReq struct {
	Code     string `json:"code" binding:"required"`
	ChatID   int64  `json:"chatId" binding:"required"`
	Username string `json:"username"`
}

func (s *Server) internalTelegramLink(c *gin.Context) {
	var req telegramLinkReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "code and chatId are required")
		return
	}
	u, err := s.store.LinkTelegram(c.Request.Context(), strings.ToLower(strings.TrimSpace(req.Code)), req.ChatID, req.Username)
	if errors.Is(err, store.ErrNotFound) {
		fail(c, http.StatusNotFound, "code is invalid or expired")
		return
	}
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

func (s *Server) chatIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("chatId"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid chat id")
		return 0, false
	}
	return id, true
}

func (s *Server) internalTelegramUser(c *gin.Context) {
	chatID, ok := s.chatIDParam(c)
	if !ok {
		return
	}
	u, err := s.store.UserByTelegramChatID(c.Request.Context(), chatID)
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

func (s *Server) internalTelegramUnlink(c *gin.Context) {
	chatID, ok := s.chatIDParam(c)
	if !ok {
		return
	}
	u, err := s.store.UserByTelegramChatID(c.Request.Context(), chatID)
	if err != nil {
		s.storeErr(c, err)
		return
	}
	if err := s.store.UnlinkTelegram(c.Request.Context(), u.ID); err != nil {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) internalStats(c *gin.Context) {
	st, err := s.store.Stats(c.Request.Context())
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, st)
}
