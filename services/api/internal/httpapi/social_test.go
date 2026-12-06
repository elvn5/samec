package httpapi

import (
	"net/http"
	"net/url"
	"testing"

	"samec/api/internal/store"
)

func (h *apiHarness) register(email, username string) authResponse {
	h.t.Helper()
	var r authResponse
	body := map[string]string{"email": email, "password": "password123", "name": email}
	if username != "" {
		body["username"] = username
	}
	h.call("POST", "/api/v1/auth/register", "", body, http.StatusCreated, &r)
	return r
}

func TestSocialFlow(t *testing.T) {
	h := newHarness(t)
	alice := h.register("alice@example.com", "alice")
	bob := h.register("bob@example.com", "bob")
	carol := h.register("carol.smith@example.com", "") // handle derived from the email
	if carol.User.Username != "carolsmith" {
		t.Fatalf("derived username = %q", carol.User.Username)
	}
	h.call("POST", "/api/v1/auth/register", "", map[string]string{"email": "x@example.com", "password": "password123", "username": "ALICE"}, http.StatusBadRequest, nil)
	h.call("POST", "/api/v1/auth/register", "", map[string]string{"email": "y@example.com", "password": "password123", "username": "home"}, http.StatusBadRequest, nil)

	// Profile edit.
	var me store.User
	h.call("PATCH", "/api/v1/me", alice.AccessToken, map[string]string{"bio": "hi there", "website": "example.com"}, http.StatusOK, &me)
	if me.Bio != "hi there" || me.Website != "https://example.com" || me.Name != "alice@example.com" {
		t.Fatalf("profile patch: %+v", me)
	}
	h.call("PATCH", "/api/v1/me", alice.AccessToken, map[string]string{"username": "bob"}, http.StatusBadRequest, nil)

	// Posts and validation.
	var post store.Post
	h.call("POST", "/api/v1/posts", alice.AccessToken, map[string]any{"body": "Hello #Samec world, @bob"}, http.StatusCreated, &post)
	h.call("POST", "/api/v1/posts", alice.AccessToken, map[string]any{"body": "   "}, http.StatusBadRequest, nil)
	long := make([]rune, 281)
	for i := range long {
		long[i] = 'я'
	}
	h.call("POST", "/api/v1/posts", alice.AccessToken, map[string]any{"body": string(long)}, http.StatusBadRequest, nil)

	// Bob follows Alice; Alice sees it in notifications.
	var prof store.Profile
	h.call("PUT", "/api/v1/users/ALICE/follow", bob.AccessToken, nil, http.StatusOK, &prof)
	if !prof.Following || prof.FollowersCount != 1 || prof.PostsCount != 1 {
		t.Fatalf("follow profile: %+v", prof)
	}
	h.call("PUT", "/api/v1/users/bob/follow", bob.AccessToken, nil, http.StatusBadRequest, nil)

	// Bob likes, reposts and replies.
	var liked store.Post
	h.call("PUT", "/api/v1/posts/"+post.ID+"/like", bob.AccessToken, nil, http.StatusOK, &liked)
	h.call("PUT", "/api/v1/posts/"+post.ID+"/like", bob.AccessToken, nil, http.StatusOK, &liked) // idempotent
	if !liked.Liked || liked.LikeCount != 1 {
		t.Fatalf("like: %+v", liked)
	}
	h.call("PUT", "/api/v1/posts/"+post.ID+"/repost", carol.AccessToken, nil, http.StatusOK, nil)
	var reply store.Post
	h.call("POST", "/api/v1/posts", bob.AccessToken, map[string]any{"body": "Nice!", "replyToId": post.ID}, http.StatusCreated, &reply)
	if reply.ReplyToUsername == nil || *reply.ReplyToUsername != "alice" {
		t.Fatalf("reply: %+v", reply)
	}
	h.call("POST", "/api/v1/posts", bob.AccessToken, map[string]any{"body": "x", "replyToId": "00000000-0000-0000-0000-000000000000"}, http.StatusNotFound, nil)

	// Following feed of Bob: Alice's post (no replies). Carol follows nobody but sees her repost.
	var feed store.FeedPage
	h.call("GET", "/api/v1/feed?tab=following", bob.AccessToken, nil, http.StatusOK, &feed)
	if len(feed.Items) != 1 || feed.Items[0].Post.ID != post.ID || !feed.Items[0].Post.Liked || feed.Items[0].Post.ReplyCount != 1 {
		t.Fatalf("bob following feed: %+v", feed)
	}
	h.call("GET", "/api/v1/feed?tab=following", carol.AccessToken, nil, http.StatusOK, &feed)
	if len(feed.Items) != 1 || feed.Items[0].RepostedBy == nil || feed.Items[0].RepostedBy.Username != "carolsmith" {
		t.Fatalf("carol following feed: %+v", feed)
	}

	// Paging through "for you".
	for i := 0; i < 4; i++ {
		h.call("POST", "/api/v1/posts", carol.AccessToken, map[string]any{"body": "post"}, http.StatusCreated, nil)
	}
	seen := map[string]bool{}
	cursor := ""
	for pages := 0; ; pages++ {
		path := "/api/v1/feed?limit=2"
		if cursor != "" {
			path += "&cursor=" + url.QueryEscape(cursor)
		}
		var page store.FeedPage
		h.call("GET", path, alice.AccessToken, nil, http.StatusOK, &page)
		for _, it := range page.Items {
			if seen[it.Post.ID] {
				t.Fatalf("post %s on two pages", it.Post.ID)
			}
			seen[it.Post.ID] = true
		}
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
		if pages > 5 {
			t.Fatal("paging does not end")
		}
	}
	if len(seen) != 5 {
		t.Fatalf("for you: %d posts, want 5", len(seen))
	}
	h.call("GET", "/api/v1/feed?cursor=garbage", alice.AccessToken, nil, http.StatusBadRequest, nil)

	// Notifications: follow, like, repost, reply (Bob was mentioned too).
	var notes store.NotificationPage
	h.call("GET", "/api/v1/notifications", alice.AccessToken, nil, http.StatusOK, &notes)
	kinds := map[string]int{}
	for _, n := range notes.Items {
		kinds[n.Kind]++
	}
	if kinds["follow"] != 1 || kinds["like"] != 1 || kinds["repost"] != 1 || kinds["reply"] != 1 || len(notes.Items) != 4 {
		t.Fatalf("alice notifications: %v", kinds)
	}
	h.call("GET", "/api/v1/notifications?filter=mentions", bob.AccessToken, nil, http.StatusOK, &notes)
	if len(notes.Items) != 1 || notes.Items[0].Kind != "mention" || notes.Items[0].Post == nil {
		t.Fatalf("bob mentions: %+v", notes)
	}
	var unread struct{ Count int }
	h.call("GET", "/api/v1/notifications/unread-count", alice.AccessToken, nil, http.StatusOK, &unread)
	if unread.Count != 4 {
		t.Fatalf("unread = %d", unread.Count)
	}
	h.call("POST", "/api/v1/notifications/read", alice.AccessToken, nil, http.StatusNoContent, nil)
	h.call("GET", "/api/v1/notifications/unread-count", alice.AccessToken, nil, http.StatusOK, &unread)
	if unread.Count != 0 {
		t.Fatalf("unread after read = %d", unread.Count)
	}
	// Unliking removes the notification.
	h.call("DELETE", "/api/v1/posts/"+post.ID+"/like", bob.AccessToken, nil, http.StatusOK, &liked)
	if liked.Liked || liked.LikeCount != 0 {
		t.Fatalf("unlike: %+v", liked)
	}

	// Thread and replies.
	var detail store.PostDetail
	h.call("GET", "/api/v1/posts/"+reply.ID, alice.AccessToken, nil, http.StatusOK, &detail)
	if len(detail.Ancestors) != 1 || detail.Ancestors[0].ID != post.ID {
		t.Fatalf("thread: %+v", detail)
	}
	h.call("GET", "/api/v1/posts/"+post.ID+"/replies", alice.AccessToken, nil, http.StatusOK, &feed)
	if len(feed.Items) != 1 || feed.Items[0].Post.ID != reply.ID {
		t.Fatalf("replies: %+v", feed)
	}

	// History.
	h.call("PUT", "/api/v1/me/history/"+post.ID, carol.AccessToken, nil, http.StatusNoContent, nil)
	h.call("PUT", "/api/v1/me/history/"+reply.ID, carol.AccessToken, nil, http.StatusNoContent, nil)
	h.call("PUT", "/api/v1/me/history/"+post.ID, carol.AccessToken, nil, http.StatusNoContent, nil) // moves to the top
	h.call("GET", "/api/v1/me/history", carol.AccessToken, nil, http.StatusOK, &feed)
	if len(feed.Items) != 2 || feed.Items[0].Post.ID != post.ID || feed.Items[0].Post.ViewCount != 1 {
		t.Fatalf("history: %+v", feed)
	}
	h.call("DELETE", "/api/v1/me/history/"+reply.ID, carol.AccessToken, nil, http.StatusNoContent, nil)
	h.call("DELETE", "/api/v1/me/history", carol.AccessToken, nil, http.StatusNoContent, nil)
	h.call("GET", "/api/v1/me/history", carol.AccessToken, nil, http.StatusOK, &feed)
	if len(feed.Items) != 0 {
		t.Fatalf("history after clear: %+v", feed)
	}

	// Explore.
	var trends []store.Trend
	h.call("GET", "/api/v1/explore/trends", alice.AccessToken, nil, http.StatusOK, &trends)
	if len(trends) != 1 || trends[0].Tag != "#samec" {
		t.Fatalf("trends: %+v", trends)
	}
	var users []store.UserSummary
	h.call("GET", "/api/v1/search/users?q=%40ali", bob.AccessToken, nil, http.StatusOK, &users)
	if len(users) != 1 || !users[0].Following {
		t.Fatalf("search users: %+v", users)
	}
	h.call("GET", "/api/v1/search/posts?q=%25", bob.AccessToken, nil, http.StatusOK, &feed) // % is literal
	if len(feed.Items) != 0 {
		t.Fatalf("search %%: %+v", feed)
	}
	h.call("GET", "/api/v1/search/posts?q=hello", bob.AccessToken, nil, http.StatusOK, &feed)
	if len(feed.Items) != 1 {
		t.Fatalf("search hello: %+v", feed)
	}
	h.call("GET", "/api/v1/explore/who-to-follow", bob.AccessToken, nil, http.StatusOK, &users)
	if len(users) != 1 || users[0].Username != "carolsmith" {
		t.Fatalf("who to follow: %+v", users)
	}

	// Profile tabs, followers, likes privacy.
	h.call("GET", "/api/v1/users/carolsmith/posts", alice.AccessToken, nil, http.StatusOK, &feed)
	if len(feed.Items) != 5 || feed.Items[4].RepostedBy == nil {
		t.Fatalf("carol posts tab: %d items", len(feed.Items))
	}
	h.call("GET", "/api/v1/users/bob/posts?tab=replies", alice.AccessToken, nil, http.StatusOK, &feed)
	if len(feed.Items) != 1 {
		t.Fatalf("bob replies tab: %+v", feed)
	}
	h.call("GET", "/api/v1/users/bob/posts?tab=likes", alice.AccessToken, nil, http.StatusForbidden, nil)
	h.call("GET", "/api/v1/users/bob/posts?tab=likes", bob.AccessToken, nil, http.StatusOK, nil)
	var followers store.UserPage
	h.call("GET", "/api/v1/users/alice/followers", carol.AccessToken, nil, http.StatusOK, &followers)
	if len(followers.Items) != 1 || followers.Items[0].Username != "bob" {
		t.Fatalf("followers: %+v", followers)
	}
	h.call("GET", "/api/v1/users/nobody", alice.AccessToken, nil, http.StatusNotFound, nil)

	// Only the author can delete; replies survive their parent.
	h.call("DELETE", "/api/v1/posts/"+post.ID, bob.AccessToken, nil, http.StatusForbidden, nil)
	h.call("DELETE", "/api/v1/posts/"+post.ID, alice.AccessToken, nil, http.StatusNoContent, nil)
	h.call("GET", "/api/v1/posts/"+post.ID, alice.AccessToken, nil, http.StatusNotFound, nil)
	h.call("GET", "/api/v1/posts/"+reply.ID, alice.AccessToken, nil, http.StatusOK, &detail)
	if detail.Post.ReplyToID != nil || len(detail.Ancestors) != 0 {
		t.Fatalf("orphaned reply: %+v", detail)
	}
	h.call("DELETE", "/api/v1/users/alice/follow", bob.AccessToken, nil, http.StatusOK, &prof)
	if prof.Following || prof.FollowersCount != 0 {
		t.Fatalf("unfollow: %+v", prof)
	}
}
