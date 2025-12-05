package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Media struct {
	URL      string `bson:"url" json:"url"`
	Type     string `bson:"type" json:"type"` // "image" | "video"
	ThumbURL string `bson:"thumb_url,omitempty" json:"thumbUrl,omitempty"`
}

type PostScope string // "global" | "anime" | "community" | "user"

type Post struct {
    ID             primitive.ObjectID  `bson:"_id,omitempty" json:"_id,omitempty"`
    AuthorID       primitive.ObjectID  `bson:"author_id" json:"author_id"`
    AuthorName     string              `bson:"author_name,omitempty" json:"author_name,omitempty"`   // ✅ NEW
    AuthorAvatar   string              `bson:"author_avatar,omitempty" json:"author_avatar,omitempty"`// ✅ NEW
    Title          string              `bson:"title,omitempty" json:"title,omitempty"`
    Body           string              `bson:"body,omitempty" json:"body,omitempty"`
    Media          []Media             `bson:"media,omitempty" json:"media,omitempty"`
    Tags           []string            `bson:"tags,omitempty" json:"tags,omitempty"`
    Scope          PostScope           `bson:"scope" json:"scope"`
    ScopeID        *primitive.ObjectID `bson:"scope_id,omitempty" json:"scope_id,omitempty"`
    IsPinned       bool                `bson:"is_pinned,omitempty" json:"is_pinned,omitempty"`
    IsFeatured     bool                `bson:"is_featured,omitempty" json:"is_featured,omitempty"`
    IsNSFW         bool                `bson:"is_nsfw,omitempty" json:"is_nsfw,omitempty"`
    IsLocked       bool                `bson:"is_locked,omitempty" json:"is_locked,omitempty"`
    IsActive       bool                `bson:"is_active,omitempty" json:"is_active,omitempty"`
    CommentCount   int                 `bson:"comment_count,omitempty" json:"comment_count,omitempty"`
    LikeCount      int                 `bson:"like_count,omitempty" json:"like_count,omitempty"`
    CreatedAt      time.Time           `bson:"created_at" json:"created_at"`
    UpdatedAt      *time.Time          `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
    Edited         bool                `bson:"edited,omitempty" json:"edited,omitempty"`
}







