package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"erkek/api/internal/store"
)

// page reads ?cursor and ?limit (1..50, default 20).
func (s *Server) page(c *gin.Context) (store.Cursor, int, bool) {
	cur, err := store.ParseCursor(c.Query("cursor"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid cursor")
		return store.Cursor{}, 0, false
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 || limit > 50 {
		limit = 20
	}
	return cur, limit, true
}

func (s *Server) respond(c *gin.Context, v any, err error) {
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

// ---- feed and posts ----

func (s *Server) homeFeed(c *gin.Context) {
	cur, limit, ok := s.page(c)
	if !ok {
		return
	}
	me := c.GetString(ctxUserID)
	switch c.DefaultQuery("tab", "for_you") {
	case "for_you":
		page, err := s.store.ForYouFeed(c.Request.Context(), me, cur, limit)
		s.respond(c, page, err)
	case "following":
		page, err := s.store.FollowingFeed(c.Request.Context(), me, cur, limit)
		s.respond(c, page, err)
	default:
		fail(c, http.StatusBadRequest, "tab must be for_you or following")
	}
}

type createPostReq struct {
	Body      string  `json:"body"`
	ReplyToID *string `json:"replyToId"`
}

func (s *Server) createPost(c *gin.Context) {
	var req createPostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid body")
		return
	}
	p, err := s.store.CreatePost(c.Request.Context(), c.GetString(ctxUserID), req.Body, req.ReplyToID)
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (s *Server) getPost(c *gin.Context) {
	d, err := s.store.PostDetail(c.Request.Context(), c.GetString(ctxUserID), c.Param("id"))
	s.respond(c, d, err)
}

func (s *Server) deletePost(c *gin.Context) {
	if err := s.store.DeletePost(c.Request.Context(), c.GetString(ctxUserID), c.Param("id")); err != nil {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) postReplies(c *gin.Context) {
	cur, limit, ok := s.page(c)
	if !ok {
		return
	}
	page, err := s.store.Replies(c.Request.Context(), c.GetString(ctxUserID), c.Param("id"), cur, limit)
	s.respond(c, page, err)
}

func (s *Server) setLike(on bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, err := s.store.SetLike(c.Request.Context(), c.GetString(ctxUserID), c.Param("id"), on)
		s.respond(c, p, err)
	}
}

func (s *Server) setRepost(on bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, err := s.store.SetRepost(c.Request.Context(), c.GetString(ctxUserID), c.Param("id"), on)
		s.respond(c, p, err)
	}
}

// ---- users ----

func (s *Server) getProfile(c *gin.Context) {
	p, err := s.store.Profile(c.Request.Context(), c.GetString(ctxUserID), c.Param("username"))
	s.respond(c, p, err)
}

func (s *Server) userPosts(c *gin.Context) {
	cur, limit, ok := s.page(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	u, err := s.store.UserByUsername(ctx, c.Param("username"))
	if err != nil {
		s.storeErr(c, err)
		return
	}
	page, err := s.store.UserFeed(ctx, c.GetString(ctxUserID), u.ID, c.DefaultQuery("tab", "posts"), cur, limit)
	s.respond(c, page, err)
}

func (s *Server) userFollows(direction string) gin.HandlerFunc {
	return func(c *gin.Context) {
		cur, limit, ok := s.page(c)
		if !ok {
			return
		}
		page, err := s.store.Follows(c.Request.Context(), c.GetString(ctxUserID), c.Param("username"), direction, cur, limit)
		s.respond(c, page, err)
	}
}

func (s *Server) setFollow(on bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, err := s.store.SetFollow(c.Request.Context(), c.GetString(ctxUserID), c.Param("username"), on)
		s.respond(c, p, err)
	}
}

// ---- explore ----

func (s *Server) searchQuery(c *gin.Context) (string, bool) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" || len(q) > 100 {
		fail(c, http.StatusBadRequest, "q must be 1–100 characters")
		return "", false
	}
	return q, true
}

func (s *Server) searchPosts(c *gin.Context) {
	q, ok := s.searchQuery(c)
	if !ok {
		return
	}
	cur, limit, ok := s.page(c)
	if !ok {
		return
	}
	page, err := s.store.SearchPosts(c.Request.Context(), c.GetString(ctxUserID), q, cur, limit)
	s.respond(c, page, err)
}

func (s *Server) searchUsers(c *gin.Context) {
	q, ok := s.searchQuery(c)
	if !ok {
		return
	}
	users, err := s.store.SearchUsers(c.Request.Context(), c.GetString(ctxUserID), q, 20)
	s.respond(c, users, err)
}

func (s *Server) trends(c *gin.Context) {
	t, err := s.store.Trends(c.Request.Context(), 10)
	s.respond(c, t, err)
}

func (s *Server) whoToFollow(c *gin.Context) {
	users, err := s.store.WhoToFollow(c.Request.Context(), c.GetString(ctxUserID), 5)
	s.respond(c, users, err)
}

// ---- notifications ----

func (s *Server) listNotifications(c *gin.Context) {
	cur, limit, ok := s.page(c)
	if !ok {
		return
	}
	filter := c.DefaultQuery("filter", "all")
	if filter != "all" && filter != "mentions" {
		fail(c, http.StatusBadRequest, "filter must be all or mentions")
		return
	}
	page, err := s.store.Notifications(c.Request.Context(), c.GetString(ctxUserID), filter, cur, limit)
	s.respond(c, page, err)
}

func (s *Server) unreadNotifications(c *gin.Context) {
	n, err := s.store.UnreadNotifications(c.Request.Context(), c.GetString(ctxUserID))
	s.respond(c, gin.H{"count": n}, err)
}

func (s *Server) readNotifications(c *gin.Context) {
	if err := s.store.MarkNotificationsRead(c.Request.Context(), c.GetString(ctxUserID)); err != nil {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- history ----

func (s *Server) history(c *gin.Context) {
	cur, limit, ok := s.page(c)
	if !ok {
		return
	}
	page, err := s.store.History(c.Request.Context(), c.GetString(ctxUserID), cur, limit)
	s.respond(c, page, err)
}

func (s *Server) recordView(c *gin.Context) {
	if err := s.store.RecordView(c.Request.Context(), c.GetString(ctxUserID), c.Param("postId")); err != nil {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) deleteView(c *gin.Context) {
	if err := s.store.DeleteView(c.Request.Context(), c.GetString(ctxUserID), c.Param("postId")); err != nil {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) clearHistory(c *gin.Context) {
	if err := s.store.ClearHistory(c.Request.Context(), c.GetString(ctxUserID)); err != nil {
		s.storeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
