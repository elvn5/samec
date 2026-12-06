package store

import (
	"time"

	"github.com/uptrace/bun"
)

// Bun models: one struct per table. The schema itself is owned by the SQL migrations in
// internal/db/migrations; `nullzero` lets the database fill defaults (ids, timestamps) on insert.

type User struct {
	bun.BaseModel `bun:"table:users" json:"-"`

	ID               string     `bun:"id,pk,nullzero,type:uuid" json:"id"`
	Email            string     `bun:"email" json:"email"`
	Name             string     `bun:"name" json:"name"`
	Username         string     `bun:"username" json:"username"`
	Bio              string     `bun:"bio" json:"bio"`
	Location         string     `bun:"location" json:"location"`
	Website          string     `bun:"website" json:"website"`
	PasswordHash     string     `bun:"password_hash" json:"-"`
	Role             string     `bun:"role,nullzero" json:"role"`
	EmailVerifiedAt  *time.Time `bun:"email_verified_at" json:"emailVerifiedAt"`
	TelegramChatID   *int64     `bun:"telegram_chat_id" json:"telegramChatId"`
	TelegramUsername *string    `bun:"telegram_username" json:"telegramUsername"`
	CreatedAt        time.Time  `bun:"created_at,nullzero" json:"createdAt"`
	UpdatedAt        time.Time  `bun:"updated_at,nullzero" json:"updatedAt"`
}

type EmailToken struct {
	bun.BaseModel `bun:"table:email_tokens"`

	ID        string     `bun:"id,pk,nullzero,type:uuid"`
	UserID    string     `bun:"user_id,type:uuid"`
	Kind      string     `bun:"kind"`
	TokenHash string     `bun:"token_hash"`
	ExpiresAt time.Time  `bun:"expires_at"`
	UsedAt    *time.Time `bun:"used_at"`
	CreatedAt time.Time  `bun:"created_at,nullzero"`
}

type TelegramLinkCode struct {
	bun.BaseModel `bun:"table:telegram_link_codes"`

	Code      string    `bun:"code,pk"`
	UserID    string    `bun:"user_id,type:uuid"`
	ExpiresAt time.Time `bun:"expires_at"`
	CreatedAt time.Time `bun:"created_at,nullzero"`
}

type Note struct {
	bun.BaseModel `bun:"table:notes" json:"-"`

	ID        string    `bun:"id,pk,nullzero,type:uuid" json:"id"`
	UserID    string    `bun:"user_id,type:uuid" json:"-"`
	Title     string    `bun:"title" json:"title"`
	Body      string    `bun:"body" json:"body"`
	CreatedAt time.Time `bun:"created_at,nullzero" json:"createdAt"`
	UpdatedAt time.Time `bun:"updated_at,nullzero" json:"updatedAt"`
}

type sessionRow struct {
	bun.BaseModel `bun:"table:sessions"`

	ID                string     `bun:"id,pk,nullzero,type:uuid"`
	UserID            string     `bun:"user_id,type:uuid"`
	RefreshTokenHash  string     `bun:"refresh_token_hash"`
	PreviousTokenHash *string    `bun:"previous_token_hash"`
	UserAgent         string     `bun:"user_agent"`
	IP                string     `bun:"ip"`
	CreatedAt         time.Time  `bun:"created_at,nullzero"`
	LastUsedAt        time.Time  `bun:"last_used_at,nullzero"`
	ExpiresAt         time.Time  `bun:"expires_at"`
	RevokedAt         *time.Time `bun:"revoked_at"`
}

type postModel struct {
	bun.BaseModel `bun:"table:posts"`

	ID        string    `bun:"id,pk,nullzero,type:uuid"`
	AuthorID  string    `bun:"author_id,type:uuid"`
	Body      string    `bun:"body"`
	ReplyToID *string   `bun:"reply_to_id,type:uuid"`
	CreatedAt time.Time `bun:"created_at,nullzero"`
}

type likeModel struct {
	bun.BaseModel `bun:"table:likes"`

	UserID string `bun:"user_id,pk,type:uuid"`
	PostID string `bun:"post_id,pk,type:uuid"`
}

type repostModel struct {
	bun.BaseModel `bun:"table:reposts"`

	UserID string `bun:"user_id,pk,type:uuid"`
	PostID string `bun:"post_id,pk,type:uuid"`
}

type followModel struct {
	bun.BaseModel `bun:"table:follows"`

	FollowerID string `bun:"follower_id,pk,type:uuid"`
	FolloweeID string `bun:"followee_id,pk,type:uuid"`
}

type notificationModel struct {
	bun.BaseModel `bun:"table:notifications"`

	ID      string     `bun:"id,pk,nullzero,type:uuid"`
	UserID  string     `bun:"user_id,type:uuid"`
	ActorID string     `bun:"actor_id,type:uuid"`
	Kind    string     `bun:"kind"`
	PostID  *string    `bun:"post_id,type:uuid"`
	ReadAt  *time.Time `bun:"read_at"`
}

type postViewModel struct {
	bun.BaseModel `bun:"table:post_views"`

	UserID   string    `bun:"user_id,pk,type:uuid"`
	PostID   string    `bun:"post_id,pk,type:uuid"`
	ViewedAt time.Time `bun:"viewed_at,nullzero"`
}
