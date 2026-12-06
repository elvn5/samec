package store

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/uptrace/bun"
)

const MaxPostLength = 280

// ---- API types ----

// UserRef is the minimal author/actor card shown next to a post.
type UserRef struct {
	ID       string `bun:"id" json:"id"`
	Username string `bun:"username" json:"username"`
	Name     string `bun:"name" json:"name"`
}

// UserSummary is a row in people lists (search, followers, who to follow).
type UserSummary struct {
	ID         string `bun:"id" json:"id"`
	Username   string `bun:"username" json:"username"`
	Name       string `bun:"name" json:"name"`
	Bio        string `bun:"bio" json:"bio"`
	Following  bool   `bun:"following" json:"following"`
	FollowsYou bool   `bun:"follows_you" json:"followsYou"`
}

type Profile struct {
	ID             string    `bun:"id" json:"id"`
	Username       string    `bun:"username" json:"username"`
	Name           string    `bun:"name" json:"name"`
	Bio            string    `bun:"bio" json:"bio"`
	Location       string    `bun:"location" json:"location"`
	Website        string    `bun:"website" json:"website"`
	CreatedAt      time.Time `bun:"created_at" json:"createdAt"`
	FollowersCount int64     `bun:"followers_count" json:"followersCount"`
	FollowingCount int64     `bun:"following_count" json:"followingCount"`
	PostsCount     int64     `bun:"posts_count" json:"postsCount"`
	Following      bool      `bun:"following" json:"following"`
	FollowsYou     bool      `bun:"follows_you" json:"followsYou"`
	IsMe           bool      `bun:"is_me" json:"isMe"`
}

type Post struct {
	ID              string    `json:"id"`
	Body            string    `json:"body"`
	Author          UserRef   `json:"author"`
	ReplyToID       *string   `json:"replyToId"`
	ReplyToUsername *string   `json:"replyToUsername"`
	CreatedAt       time.Time `json:"createdAt"`
	ReplyCount      int64     `json:"replyCount"`
	RepostCount     int64     `json:"repostCount"`
	LikeCount       int64     `json:"likeCount"`
	ViewCount       int64     `json:"viewCount"`
	Liked           bool      `json:"liked"`
	Reposted        bool      `json:"reposted"`
}

// FeedItem is a post in a timeline. RepostedBy is set when it appears because someone reposted it;
// At is the time the item is sorted by (posted, reposted, liked or viewed).
type FeedItem struct {
	Post       Post      `json:"post"`
	RepostedBy *UserRef  `json:"repostedBy"`
	At         time.Time `json:"at"`
}

type FeedPage struct {
	Items      []FeedItem `json:"items"`
	NextCursor *string    `json:"nextCursor"`
}

type PostDetail struct {
	Post      Post   `json:"post"`
	Ancestors []Post `json:"ancestors"`
}

type UserPage struct {
	Items      []UserSummary `json:"items"`
	NextCursor *string       `json:"nextCursor"`
}

type Trend struct {
	Tag   string `bun:"tag" json:"tag"`
	Posts int64  `bun:"posts" json:"posts"`
}

type Notification struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Actor     UserRef    `json:"actor"`
	Post      *Post      `json:"post"`
	CreatedAt time.Time  `json:"createdAt"`
	Read      bool       `json:"read"`
	ReadAt    *time.Time `json:"-"`
}

type NotificationPage struct {
	Items      []Notification `json:"items"`
	NextCursor *string        `json:"nextCursor"`
}

// ---- cursors: opaque "<unix nanos>_<uuid>" ----

type Cursor struct {
	At time.Time
	ID string
}

var endOfTime = Cursor{At: time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), ID: "ffffffff-ffff-ffff-ffff-ffffffffffff"}

func encodeCursor(at time.Time, id string) *string {
	c := base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(at.UnixNano(), 10) + "_" + id))
	return &c
}

// ParseCursor decodes a cursor from the client; "" means "from the newest".
func ParseCursor(s string) (Cursor, error) {
	if s == "" {
		return endOfTime, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return Cursor{}, ValidationError{Msg: "invalid cursor"}
	}
	ns, id, ok := strings.Cut(string(raw), "_")
	n, perr := strconv.ParseInt(ns, 10, 64)
	if !ok || perr != nil || len(id) != 36 {
		return Cursor{}, ValidationError{Msg: "invalid cursor"}
	}
	return Cursor{At: time.Unix(0, n).UTC(), ID: id}, nil
}

// ---- posts ----

var mentionRe = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])@([A-Za-z0-9_]{3,15})`)

// postRow is one hydrated post as selected by postsSQL.
type postRow struct {
	ID              string    `bun:"id"`
	Body            string    `bun:"body"`
	ReplyToID       *string   `bun:"reply_to_id"`
	CreatedAt       time.Time `bun:"created_at"`
	AuthorID        string    `bun:"author_id"`
	AuthorUsername  string    `bun:"author_username"`
	AuthorName      string    `bun:"author_name"`
	ReplyToUsername *string   `bun:"reply_to_username"`
	ReplyCount      int64     `bun:"reply_count"`
	RepostCount     int64     `bun:"repost_count"`
	LikeCount       int64     `bun:"like_count"`
	ViewCount       int64     `bun:"view_count"`
	Liked           bool      `bun:"liked"`
	Reposted        bool      `bun:"reposted"`
}

func (r postRow) post() Post {
	return Post{
		ID: r.ID, Body: r.Body, ReplyToID: r.ReplyToID, ReplyToUsername: r.ReplyToUsername, CreatedAt: r.CreatedAt,
		Author:     UserRef{ID: r.AuthorID, Username: r.AuthorUsername, Name: r.AuthorName},
		ReplyCount: r.ReplyCount, RepostCount: r.RepostCount, LikeCount: r.LikeCount, ViewCount: r.ViewCount,
		Liked: r.Liked, Reposted: r.Reposted,
	}
}

const postsSQL = `
SELECT p.id, p.body, p.reply_to_id, p.created_at,
       u.id AS author_id, u.username AS author_username, u.name AS author_name,
       pu.username AS reply_to_username,
       (SELECT count(*) FROM posts c WHERE c.reply_to_id = p.id)  AS reply_count,
       (SELECT count(*) FROM reposts r WHERE r.post_id = p.id)    AS repost_count,
       (SELECT count(*) FROM likes l WHERE l.post_id = p.id)      AS like_count,
       (SELECT count(*) FROM post_views v WHERE v.post_id = p.id) AS view_count,
       EXISTS (SELECT 1 FROM likes l WHERE l.post_id = p.id AND l.user_id = ?0)   AS liked,
       EXISTS (SELECT 1 FROM reposts r WHERE r.post_id = p.id AND r.user_id = ?0) AS reposted
FROM posts p
JOIN users u ON u.id = p.author_id
LEFT JOIN posts pp ON pp.id = p.reply_to_id
LEFT JOIN users pu ON pu.id = pp.author_id
WHERE p.id IN (?1)`

// postsByID loads posts as seen by viewer, keyed by id.
func (s *Store) postsByID(ctx context.Context, viewer string, ids []string) (map[string]Post, error) {
	out := make(map[string]Post, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var rows []postRow
	err := s.db.NewRaw(postsSQL, viewer, bun.List(ids)).Scan(ctx, &rows)
	if err != nil {
		return nil, mapErr(err)
	}
	for _, r := range rows {
		out[r.ID] = r.post()
	}
	return out, nil
}

func (s *Store) postByID(ctx context.Context, viewer, id string) (Post, error) {
	m, err := s.postsByID(ctx, viewer, []string{id})
	if err != nil {
		return Post{}, err
	}
	p, ok := m[id]
	if !ok {
		return Post{}, ErrNotFound
	}
	return p, nil
}

// CreatePost publishes a post (or a reply) and notifies the replied-to author and mentioned users.
func (s *Store) CreatePost(ctx context.Context, authorID, body string, replyToID *string) (Post, error) {
	body = strings.TrimSpace(body)
	if n := utf8.RuneCountInString(body); n == 0 || n > MaxPostLength {
		return Post{}, ValidationError{Msg: fmt.Sprintf("post must be 1–%d characters", MaxPostLength)}
	}
	if replyToID != nil && *replyToID == "" {
		replyToID = nil
	}
	p := postModel{AuthorID: authorID, Body: body, ReplyToID: replyToID}
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&p).Returning("*").Exec(ctx); err != nil {
			return mapErr(err)
		}
		notified := map[string]bool{authorID: true}
		var notes []notificationModel
		if replyToID != nil {
			var parentAuthor string
			if err := tx.NewSelect().Model((*postModel)(nil)).Column("author_id").Where("id = ?", *replyToID).Scan(ctx, &parentAuthor); err != nil {
				return mapErr(err)
			}
			if !notified[parentAuthor] {
				notified[parentAuthor] = true
				notes = append(notes, notificationModel{UserID: parentAuthor, ActorID: authorID, Kind: "reply", PostID: &p.ID})
			}
		}
		if handles := mentions(body); len(handles) > 0 {
			var ids []string
			if err := tx.NewSelect().Model((*User)(nil)).Column("id").Where("lower(username) IN (?)", bun.List(handles)).Scan(ctx, &ids); err != nil {
				return mapErr(err)
			}
			for _, id := range ids {
				if !notified[id] {
					notified[id] = true
					notes = append(notes, notificationModel{UserID: id, ActorID: authorID, Kind: "mention", PostID: &p.ID})
				}
			}
		}
		if len(notes) > 0 {
			if _, err := tx.NewInsert().Model(&notes).On("CONFLICT DO NOTHING").Exec(ctx); err != nil {
				return mapErr(err)
			}
		}
		return nil
	})
	if err != nil {
		return Post{}, err
	}
	return s.postByID(ctx, authorID, p.ID)
}

func mentions(body string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range mentionRe.FindAllStringSubmatch(body, 20) {
		h := strings.ToLower(m[1])
		if !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	return out
}

func (s *Store) DeletePost(ctx context.Context, userID, postID string) error {
	var author string
	if err := s.db.NewSelect().Model((*postModel)(nil)).Column("author_id").Where("id = ?", postID).Scan(ctx, &author); err != nil {
		return mapErr(err)
	}
	if author != userID {
		return ErrForbidden
	}
	return mustAffect(s.db.NewDelete().Model((*postModel)(nil)).Where("id = ?", postID).Exec(ctx))
}

// PostDetail returns the post and the chain of posts it replies to, oldest first.
func (s *Store) PostDetail(ctx context.Context, viewer, postID string) (PostDetail, error) {
	p, err := s.postByID(ctx, viewer, postID)
	if err != nil {
		return PostDetail{}, err
	}
	var ids []string
	err = s.db.NewRaw(`
		WITH RECURSIVE chain AS (
			SELECT reply_to_id AS id, 1 AS depth FROM posts WHERE id = ?
			UNION ALL
			SELECT p.reply_to_id, chain.depth + 1 FROM posts p JOIN chain ON p.id = chain.id WHERE chain.depth < 30
		)
		SELECT id FROM chain WHERE id IS NOT NULL ORDER BY depth DESC`, postID).Scan(ctx, &ids)
	if err != nil {
		return PostDetail{}, mapErr(err)
	}
	m, err := s.postsByID(ctx, viewer, ids)
	if err != nil {
		return PostDetail{}, err
	}
	d := PostDetail{Post: p, Ancestors: []Post{}}
	for _, id := range ids {
		if a, ok := m[id]; ok {
			d.Ancestors = append(d.Ancestors, a)
		}
	}
	return d, nil
}

// ---- likes and reposts ----

// SetLike likes or unlikes a post and returns it with fresh counters.
func (s *Store) SetLike(ctx context.Context, userID, postID string, on bool) (Post, error) {
	return s.setReaction(ctx, userID, postID, on, &likeModel{UserID: userID, PostID: postID}, "like")
}

// SetRepost reposts or un-reposts a post and returns it with fresh counters.
func (s *Store) SetRepost(ctx context.Context, userID, postID string, on bool) (Post, error) {
	return s.setReaction(ctx, userID, postID, on, &repostModel{UserID: userID, PostID: postID}, "repost")
}

func (s *Store) setReaction(ctx context.Context, userID, postID string, on bool, model any, kind string) (Post, error) {
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var author string
		if err := tx.NewSelect().Model((*postModel)(nil)).Column("author_id").Where("id = ?", postID).Scan(ctx, &author); err != nil {
			return mapErr(err)
		}
		if on {
			res, err := tx.NewInsert().Model(model).On("CONFLICT DO NOTHING").Exec(ctx)
			if err != nil {
				return mapErr(err)
			}
			if n, _ := res.RowsAffected(); n == 1 && author != userID {
				_, err = tx.NewInsert().Model(&notificationModel{UserID: author, ActorID: userID, Kind: kind, PostID: &postID}).
					On("CONFLICT DO NOTHING").Exec(ctx)
				return mapErr(err)
			}
			return nil
		}
		if _, err := tx.NewDelete().Model(model).WherePK().Exec(ctx); err != nil {
			return mapErr(err)
		}
		_, err := tx.NewDelete().Model((*notificationModel)(nil)).
			Where("user_id = ? AND actor_id = ? AND kind = ? AND post_id = ?", author, userID, kind, postID).Exec(ctx)
		return mapErr(err)
	})
	if err != nil {
		return Post{}, err
	}
	return s.postByID(ctx, userID, postID)
}

// ---- timelines ----

// feedRow is one timeline entry before its post is loaded.
type feedRow struct {
	PostID           string    `bun:"post_id"`
	SortAt           time.Time `bun:"sort_at"`
	ReposterID       *string   `bun:"reposter_id"`
	ReposterUsername *string   `bun:"reposter_username"`
	ReposterName     *string   `bun:"reposter_name"`
}

// feed pages through `inner`, a query yielding (post_id, sort_at, reposter_id), newest first.
// Inner placeholders must be indexed (?0, ?1, ...): the paging arguments follow them.
func (s *Store) feed(ctx context.Context, viewer string, cur Cursor, limit int, inner string, args ...any) (FeedPage, error) {
	n := len(args)
	q := `SELECT i.post_id, i.sort_at, i.reposter_id, ru.username AS reposter_username, ru.name AS reposter_name
		FROM (` + inner + `) i
		LEFT JOIN users ru ON ru.id = i.reposter_id
		WHERE (i.sort_at, i.post_id) < (?` + strconv.Itoa(n) + `::timestamptz, ?` + strconv.Itoa(n+1) + `::uuid)
		ORDER BY i.sort_at DESC, i.post_id DESC
		LIMIT ?` + strconv.Itoa(n+2)
	args = append(args, cur.At, cur.ID, limit+1)
	var rows []feedRow
	if err := s.db.NewRaw(q, args...).Scan(ctx, &rows); err != nil {
		return FeedPage{}, mapErr(err)
	}
	page := FeedPage{Items: []FeedItem{}}
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[limit-1]
		page.NextCursor = encodeCursor(last.SortAt, last.PostID)
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.PostID
	}
	posts, err := s.postsByID(ctx, viewer, ids)
	if err != nil {
		return FeedPage{}, err
	}
	for _, r := range rows {
		p, ok := posts[r.PostID]
		if !ok {
			continue // deleted between the two queries
		}
		item := FeedItem{Post: p, At: r.SortAt}
		if r.ReposterID != nil {
			item.RepostedBy = &UserRef{ID: *r.ReposterID, Username: deref(r.ReposterUsername), Name: deref(r.ReposterName)}
		}
		page.Items = append(page.Items, item)
	}
	return page, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// FollowingFeed: posts and reposts by the viewer and the people they follow; a post reposted
// several times appears once, at its latest repost.
func (s *Store) FollowingFeed(ctx context.Context, viewer string, cur Cursor, limit int) (FeedPage, error) {
	return s.feed(ctx, viewer, cur, limit, `
		SELECT DISTINCT ON (post_id) post_id, sort_at, reposter_id FROM (
			SELECT p.id AS post_id, p.created_at AS sort_at, NULL::uuid AS reposter_id
			FROM posts p
			WHERE p.reply_to_id IS NULL
			  AND (p.author_id = ?0 OR p.author_id IN (SELECT followee_id FROM follows WHERE follower_id = ?0))
			UNION ALL
			SELECT r.post_id, r.created_at, r.user_id
			FROM reposts r
			WHERE r.user_id = ?0 OR r.user_id IN (SELECT followee_id FROM follows WHERE follower_id = ?0)
		) x
		ORDER BY post_id, sort_at DESC`, viewer)
}

// ForYouFeed: every top-level post, newest first.
func (s *Store) ForYouFeed(ctx context.Context, viewer string, cur Cursor, limit int) (FeedPage, error) {
	return s.feed(ctx, viewer, cur, limit,
		`SELECT id AS post_id, created_at AS sort_at, NULL::uuid AS reposter_id FROM posts WHERE reply_to_id IS NULL`)
}

// UserFeed is a profile tab: "posts" (posts and reposts), "replies" (everything they wrote) or "likes".
func (s *Store) UserFeed(ctx context.Context, viewer, userID, tab string, cur Cursor, limit int) (FeedPage, error) {
	switch tab {
	case "", "posts":
		return s.feed(ctx, viewer, cur, limit, `
			SELECT id AS post_id, created_at AS sort_at, NULL::uuid AS reposter_id FROM posts
			WHERE author_id = ?0 AND reply_to_id IS NULL
			UNION ALL
			SELECT post_id, created_at, user_id FROM reposts WHERE user_id = ?0`, userID)
	case "replies":
		return s.feed(ctx, viewer, cur, limit,
			`SELECT id AS post_id, created_at AS sort_at, NULL::uuid AS reposter_id FROM posts WHERE author_id = ?0`, userID)
	case "likes":
		// Likes are private, as on most networks today.
		if viewer != userID {
			return FeedPage{}, ErrForbidden
		}
		return s.feed(ctx, viewer, cur, limit,
			`SELECT post_id, created_at AS sort_at, NULL::uuid AS reposter_id FROM likes WHERE user_id = ?0`, userID)
	default:
		return FeedPage{}, ValidationError{Msg: "tab must be posts, replies or likes"}
	}
}

// Replies lists direct replies to a post, newest first.
func (s *Store) Replies(ctx context.Context, viewer, postID string, cur Cursor, limit int) (FeedPage, error) {
	return s.feed(ctx, viewer, cur, limit,
		`SELECT id AS post_id, created_at AS sort_at, NULL::uuid AS reposter_id FROM posts WHERE reply_to_id = ?0`, postID)
}

// SearchPosts finds posts containing the text (case-insensitive).
func (s *Store) SearchPosts(ctx context.Context, viewer, text string, cur Cursor, limit int) (FeedPage, error) {
	return s.feed(ctx, viewer, cur, limit,
		`SELECT id AS post_id, created_at AS sort_at, NULL::uuid AS reposter_id FROM posts WHERE body ILIKE ?0`, likePattern(text))
}

func likePattern(text string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(strings.TrimSpace(text)) + "%"
}

// ---- history ----

func (s *Store) RecordView(ctx context.Context, userID, postID string) error {
	_, err := s.db.NewInsert().Model(&postViewModel{UserID: userID, PostID: postID}).
		On("CONFLICT (user_id, post_id) DO UPDATE").Set("viewed_at = now()").Exec(ctx)
	return mapErr(err)
}

func (s *Store) History(ctx context.Context, userID string, cur Cursor, limit int) (FeedPage, error) {
	return s.feed(ctx, userID, cur, limit,
		`SELECT post_id, viewed_at AS sort_at, NULL::uuid AS reposter_id FROM post_views WHERE user_id = ?0`, userID)
}

func (s *Store) DeleteView(ctx context.Context, userID, postID string) error {
	return mustAffect(s.db.NewDelete().Model((*postViewModel)(nil)).Where("user_id = ? AND post_id = ?", userID, postID).Exec(ctx))
}

func (s *Store) ClearHistory(ctx context.Context, userID string) error {
	_, err := s.db.NewDelete().Model((*postViewModel)(nil)).Where("user_id = ?", userID).Exec(ctx)
	return mapErr(err)
}

// ---- profiles and follows ----

const profileSQL = `
SELECT u.id, u.username, u.name, u.bio, u.location, u.website, u.created_at,
       (SELECT count(*) FROM follows WHERE followee_id = u.id) AS followers_count,
       (SELECT count(*) FROM follows WHERE follower_id = u.id) AS following_count,
       (SELECT count(*) FROM posts WHERE author_id = u.id)     AS posts_count,
       EXISTS (SELECT 1 FROM follows WHERE follower_id = ?0 AND followee_id = u.id) AS following,
       EXISTS (SELECT 1 FROM follows WHERE follower_id = u.id AND followee_id = ?0) AS follows_you,
       u.id = ?0 AS is_me
FROM users u
WHERE lower(u.username) = lower(?1)`

func (s *Store) Profile(ctx context.Context, viewer, username string) (Profile, error) {
	var p Profile
	err := s.db.NewRaw(profileSQL, viewer, username).Scan(ctx, &p)
	return p, mapErr(err)
}

// SetFollow follows or unfollows a user and returns their refreshed profile.
func (s *Store) SetFollow(ctx context.Context, viewer, username string, on bool) (Profile, error) {
	target, err := s.UserByUsername(ctx, username)
	if err != nil {
		return Profile{}, err
	}
	if target.ID == viewer {
		return Profile{}, ValidationError{Msg: "you cannot follow yourself"}
	}
	err = s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		f := &followModel{FollowerID: viewer, FolloweeID: target.ID}
		if on {
			res, err := tx.NewInsert().Model(f).On("CONFLICT DO NOTHING").Exec(ctx)
			if err != nil {
				return mapErr(err)
			}
			if n, _ := res.RowsAffected(); n == 1 {
				_, err = tx.NewInsert().Model(&notificationModel{UserID: target.ID, ActorID: viewer, Kind: "follow"}).
					On("CONFLICT DO NOTHING").Exec(ctx)
			}
			return mapErr(err)
		}
		if _, err := tx.NewDelete().Model(f).WherePK().Exec(ctx); err != nil {
			return mapErr(err)
		}
		_, err := tx.NewDelete().Model((*notificationModel)(nil)).
			Where("user_id = ? AND actor_id = ? AND kind = 'follow'", target.ID, viewer).Exec(ctx)
		return mapErr(err)
	})
	if err != nil {
		return Profile{}, err
	}
	return s.Profile(ctx, viewer, target.Username)
}

const summaryColumns = `u.id, u.username, u.name, u.bio,
	EXISTS (SELECT 1 FROM follows WHERE follower_id = ?0 AND followee_id = u.id) AS following,
	EXISTS (SELECT 1 FROM follows WHERE follower_id = u.id AND followee_id = ?0) AS follows_you`

// Follows lists followers (direction "followers") or followed accounts ("following") of a user.
func (s *Store) Follows(ctx context.Context, viewer, username, direction string, cur Cursor, limit int) (UserPage, error) {
	target, err := s.UserByUsername(ctx, username)
	if err != nil {
		return UserPage{}, err
	}
	join, filter := "f.follower_id", "f.followee_id" // followers: users who follow target
	if direction == "following" {
		join, filter = "f.followee_id", "f.follower_id"
	}
	var rows []struct {
		UserSummary
		SortAt time.Time `bun:"sort_at"`
	}
	err = s.db.NewRaw(`SELECT `+summaryColumns+`, f.created_at AS sort_at
		FROM follows f JOIN users u ON u.id = `+join+`
		WHERE `+filter+` = ?1 AND (f.created_at, u.id) < (?2::timestamptz, ?3::uuid)
		ORDER BY f.created_at DESC, u.id DESC LIMIT ?4`, viewer, target.ID, cur.At, cur.ID, limit+1).Scan(ctx, &rows)
	if err != nil {
		return UserPage{}, mapErr(err)
	}
	page := UserPage{Items: []UserSummary{}}
	if len(rows) > limit {
		rows = rows[:limit]
		page.NextCursor = encodeCursor(rows[limit-1].SortAt, rows[limit-1].ID)
	}
	for _, r := range rows {
		page.Items = append(page.Items, r.UserSummary)
	}
	return page, nil
}

// SearchUsers matches username or display name, most-followed first.
func (s *Store) SearchUsers(ctx context.Context, viewer, text string, limit int) ([]UserSummary, error) {
	out := []UserSummary{}
	text = strings.TrimPrefix(strings.TrimSpace(text), "@")
	err := s.db.NewRaw(`SELECT `+summaryColumns+` FROM users u
		WHERE u.username ILIKE ?1 OR u.name ILIKE ?1
		ORDER BY (SELECT count(*) FROM follows WHERE followee_id = u.id) DESC, u.created_at DESC
		LIMIT ?2`, viewer, likePattern(text), limit).Scan(ctx, &out)
	return out, mapErr(err)
}

// WhoToFollow suggests popular accounts the viewer does not follow yet.
func (s *Store) WhoToFollow(ctx context.Context, viewer string, limit int) ([]UserSummary, error) {
	out := []UserSummary{}
	err := s.db.NewRaw(`SELECT `+summaryColumns+` FROM users u
		WHERE u.id <> ?0 AND NOT EXISTS (SELECT 1 FROM follows WHERE follower_id = ?0 AND followee_id = u.id)
		ORDER BY (SELECT count(*) FROM follows WHERE followee_id = u.id) DESC, u.created_at DESC
		LIMIT ?1`, viewer, limit).Scan(ctx, &out)
	return out, mapErr(err)
}

// Trends returns the most used hashtags of the last 7 days.
func (s *Store) Trends(ctx context.Context, limit int) ([]Trend, error) {
	out := []Trend{}
	err := s.db.NewRaw(`SELECT '#' || lower(m[1]) AS tag, count(DISTINCT p.id) AS posts
		FROM posts p, regexp_matches(p.body, '#([[:alnum:]_]+)', 'g') AS m
		WHERE p.created_at > now() - interval '7 days'
		GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT ?`, limit).Scan(ctx, &out)
	return out, mapErr(err)
}

// ---- notifications ----

// Notifications lists the user's notifications; filter "mentions" keeps replies and mentions.
func (s *Store) Notifications(ctx context.Context, userID, filter string, cur Cursor, limit int) (NotificationPage, error) {
	kinds := "('like', 'repost', 'reply', 'mention', 'follow')"
	if filter == "mentions" {
		kinds = "('reply', 'mention')"
	}
	var rows []struct {
		ID            string     `bun:"id"`
		Kind          string     `bun:"kind"`
		PostID        *string    `bun:"post_id"`
		CreatedAt     time.Time  `bun:"created_at"`
		ReadAt        *time.Time `bun:"read_at"`
		ActorID       string     `bun:"actor_id"`
		ActorUsername string     `bun:"actor_username"`
		ActorName     string     `bun:"actor_name"`
	}
	err := s.db.NewRaw(`SELECT n.id, n.kind, n.post_id, n.created_at, n.read_at,
			a.id AS actor_id, a.username AS actor_username, a.name AS actor_name
		FROM notifications n JOIN users a ON a.id = n.actor_id
		WHERE n.user_id = ? AND n.kind IN `+kinds+` AND (n.created_at, n.id) < (?::timestamptz, ?::uuid)
		ORDER BY n.created_at DESC, n.id DESC LIMIT ?`, userID, cur.At, cur.ID, limit+1).Scan(ctx, &rows)
	if err != nil {
		return NotificationPage{}, mapErr(err)
	}
	page := NotificationPage{Items: []Notification{}}
	if len(rows) > limit {
		rows = rows[:limit]
		page.NextCursor = encodeCursor(rows[limit-1].CreatedAt, rows[limit-1].ID)
	}
	var ids []string
	for _, r := range rows {
		if r.PostID != nil {
			ids = append(ids, *r.PostID)
		}
	}
	posts, err := s.postsByID(ctx, userID, ids)
	if err != nil {
		return NotificationPage{}, err
	}
	for _, r := range rows {
		n := Notification{
			ID: r.ID, Kind: r.Kind, CreatedAt: r.CreatedAt, Read: r.ReadAt != nil,
			Actor: UserRef{ID: r.ActorID, Username: r.ActorUsername, Name: r.ActorName},
		}
		if r.PostID != nil {
			if p, ok := posts[*r.PostID]; ok {
				n.Post = &p
			}
		}
		page.Items = append(page.Items, n)
	}
	return page, nil
}

func (s *Store) UnreadNotifications(ctx context.Context, userID string) (int64, error) {
	n, err := s.db.NewSelect().Model((*notificationModel)(nil)).Where("user_id = ? AND read_at IS NULL", userID).Count(ctx)
	return n, mapErr(err)
}

func (s *Store) MarkNotificationsRead(ctx context.Context, userID string) error {
	_, err := s.db.NewUpdate().Model((*notificationModel)(nil)).Set("read_at = now()").
		Where("user_id = ? AND read_at IS NULL", userID).Exec(ctx)
	return mapErr(err)
}
