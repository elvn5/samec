package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"erkek/api/internal/auth"
	"erkek/api/internal/store"
)

func (s *Server) adminStats(c *gin.Context) {
	st, err := s.store.Stats(c.Request.Context())
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, st)
}

func (s *Server) adminTables(c *gin.Context) {
	tables, err := s.admin.Tables(c.Request.Context())
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, tables)
}

// table loads and validates the :table path parameter against the catalog.
func (s *Server) table(c *gin.Context) (store.Table, bool) {
	t, err := s.admin.Table(c.Request.Context(), c.Param("table"))
	if err != nil {
		s.storeErr(c, err)
		return store.Table{}, false
	}
	return t, true
}

func (s *Server) adminTable(c *gin.Context) {
	if t, ok := s.table(c); ok {
		c.JSON(http.StatusOK, t)
	}
}

func (s *Server) adminRows(c *gin.Context) {
	t, ok := s.table(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	p := store.ListParams{
		Page:  page,
		Limit: limit,
		Sort:  c.Query("sort"),
		Desc:  c.Query("order") == "desc",
		Query: c.Query("q"),
	}
	rows, total, err := s.admin.Rows(c.Request.Context(), t, p)
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"rows": rows, "total": total, "page": max(p.Page, 1)})
}

func (s *Server) adminGet(c *gin.Context) {
	t, ok := s.table(c)
	if !ok {
		return
	}
	row, err := s.admin.Get(c.Request.Context(), t, c.Param("id"))
	if err != nil {
		s.storeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, row)
}

// writeValues decodes the JSON body, strips secret columns and applies table-specific hooks.
func (s *Server) writeValues(c *gin.Context, t store.Table) (map[string]any, bool) {
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	dec.UseNumber()
	var values map[string]any
	if err := dec.Decode(&values); err != nil {
		fail(c, http.StatusBadRequest, "body must be a JSON object")
		return nil, false
	}
	for k := range values {
		if store.IsHiddenColumn(k) {
			delete(values, k)
		}
	}
	// users: accept a plain "password" and store its hash.
	if t.Name == "users" {
		if pw, ok := values["password"]; ok {
			delete(values, "password")
			str, _ := pw.(string)
			if str != "" {
				hash, err := auth.HashPassword(str)
				if err != nil {
					fail(c, http.StatusBadRequest, err.Error())
					return nil, false
				}
				values["password_hash"] = hash
			}
		}
	}
	return values, true
}

func (s *Server) adminInsert(c *gin.Context) {
	t, ok := s.table(c)
	if !ok {
		return
	}
	values, ok := s.writeValues(c, t)
	if !ok {
		return
	}
	row, err := s.admin.Insert(c.Request.Context(), t, values)
	if err != nil {
		s.adminWriteErr(c, err)
		return
	}
	s.log.Info("admin insert", "admin", c.GetString(ctxUserID), "table", t.Name)
	c.JSON(http.StatusCreated, row)
}

func (s *Server) adminUpdate(c *gin.Context) {
	t, ok := s.table(c)
	if !ok {
		return
	}
	values, ok := s.writeValues(c, t)
	if !ok {
		return
	}
	row, err := s.admin.Update(c.Request.Context(), t, c.Param("id"), values)
	if err != nil {
		s.adminWriteErr(c, err)
		return
	}
	s.log.Info("admin update", "admin", c.GetString(ctxUserID), "table", t.Name, "id", c.Param("id"))
	c.JSON(http.StatusOK, row)
}

func (s *Server) adminDelete(c *gin.Context) {
	t, ok := s.table(c)
	if !ok {
		return
	}
	if t.Name == "users" && c.Param("id") == c.GetString(ctxUserID) {
		fail(c, http.StatusBadRequest, "you cannot delete yourself")
		return
	}
	if err := s.admin.Delete(c.Request.Context(), t, c.Param("id")); err != nil {
		s.adminWriteErr(c, err)
		return
	}
	s.log.Info("admin delete", "admin", c.GetString(ctxUserID), "table", t.Name, "id", c.Param("id"))
	c.Status(http.StatusNoContent)
}

// adminWriteErr surfaces Postgres constraint/cast errors to the admin as 400s.
func (s *Server) adminWriteErr(c *gin.Context, err error) {
	if msg, ok := store.PgErrorMessage(err); ok {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	s.storeErr(c, err)
}

type notifyReq struct {
	Text string `json:"text" binding:"required,max=4000"`
}

func (s *Server) adminNotifyUser(c *gin.Context) {
	var req notifyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "text is required")
		return
	}
	u, err := s.store.UserByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		s.storeErr(c, err)
		return
	}
	if u.TelegramChatID == nil {
		fail(c, http.StatusBadRequest, "user has not linked Telegram")
		return
	}
	if s.notifier == nil {
		fail(c, http.StatusServiceUnavailable, "bot is not configured")
		return
	}
	if err := s.notifier.Telegram(c.Request.Context(), *u.TelegramChatID, req.Text); err != nil {
		fail(c, http.StatusBadGateway, "bot error: "+err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}
