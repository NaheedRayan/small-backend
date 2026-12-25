package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	inmemory "github.com/NaheedRayan/small-backend/internal/adapter/repository/in_memory"
	"github.com/NaheedRayan/small-backend/internal/usecase"
	"github.com/golang-jwt/jwt/v5"
)

var testSecret = []byte("test-secret-that-is-32-bytes-long")

type api struct {
	t      *testing.T
	router http.Handler
}

func newAPI(t *testing.T) api {
	posts := inmemory.NewInMemoryPostRepository()
	users := inmemory.NewInMemoryUserRepository()
	comments := inmemory.NewInMemoryCommentRepository()
	likes := inmemory.NewInMemoryLikeRepository()
	return api{t, routes(deps{
		Posts:    usecase.NewPostUseCase(posts, comments, likes),
		Users:    usecase.NewUserUseCase(users),
		Comments: usecase.NewCommentUseCase(comments, posts, users),
		Likes:    usecase.NewLikeUseCase(likes, posts, users),
		Auth:     usecase.NewAuthUseCase(users, inmemory.NewInMemoryRefreshTokenRepository(), testSecret),
	})}
}

func (a api) call(method, path, token, body string, want int) map[string]any {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	if rec.Code != want {
		a.t.Fatalf("%s %s: status %d, want %d: %s", method, path, rec.Code, want, rec.Body)
	}
	out := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out
}

// signup registers and logs in, returning the user's ID and tokens.
func (a api) signup(name string) (id, access, refresh string) {
	a.t.Helper()
	body := `{"username":"` + name + `","email":"` + name + `@example.com","password":"password123"}`
	user := a.call("POST", "/users", "", body, 201)
	if _, leaked := user["password"]; leaked {
		a.t.Fatal("password returned in response")
	}
	tokens := a.call("POST", "/auth/login", "", body, 200)
	return user["id"].(string), tokens["access_token"].(string), tokens["refresh_token"].(string)
}

func TestPostsCommentsAndLikes(t *testing.T) {
	a := newAPI(t)
	amyID, amy, _ := a.signup("amy")
	_, bo, _ := a.signup("bob")

	a.call("POST", "/posts", "", `{"title":"t","content":"c"}`, 401)
	post := a.call("POST", "/posts", amy, `{"title":"t","content":"c"}`, 201)
	if post["author_id"] != amyID {
		t.Fatalf("author_id = %v, want %v", post["author_id"], amyID)
	}
	path := "/posts/" + post["id"].(string)

	// Drafts are private and only the author can change them.
	a.call("GET", path, "", "", 404)
	a.call("GET", path, bo, "", 404)
	a.call("PUT", path, bo, `{"title":"x","content":"y"}`, 403)
	a.call("POST", path+"/publish", bo, "", 403)
	a.call("DELETE", path, bo, "", 403)
	a.call("POST", path+"/likes", amy, "", 409)

	// A rejected update leaves the post unchanged.
	a.call("PUT", path, amy, `{"title":"","content":"new"}`, 400)
	if got := a.call("GET", path, amy, "", 200); got["title"] != "t" || got["content"] != "c" {
		t.Fatalf("post changed: %v", got)
	}

	a.call("POST", path+"/publish", amy, "", 204)
	comment := a.call("POST", path+"/comments", amy, `{"content":"hi"}`, 201)
	a.call("POST", path+"/likes", amy, "", 204)
	a.call("POST", path+"/likes", amy, "", 409)
	if got := a.call("GET", path, "", "", 200); got["likes"] != float64(1) || got["comments"] != float64(1) {
		t.Fatalf("counts wrong: %v", got)
	}
	commentPath := "/comments/" + comment["id"].(string)
	a.call("DELETE", commentPath, bo, "", 403)
	a.call("DELETE", commentPath, amy, "", 204)
	a.call("DELETE", path+"/likes", amy, "", 204)
}

func TestLoginIsRateLimited(t *testing.T) {
	a := newAPI(t)
	body := `{"username":"nobody","password":"password123"}`
	for range 10 {
		a.call("POST", "/auth/login", "", body, 401)
	}
	a.call("POST", "/auth/login", "", body, 429)
}

func TestRefreshRotationAndLogout(t *testing.T) {
	a := newAPI(t)
	_, _, first := a.signup("amy")
	body := func(token string) string { return `{"refresh_token":"` + token + `"}` }

	a.call("POST", "/auth/login", "", `{"username":"amy","password":"wrong-password"}`, 401)
	a.call("POST", "/auth/login", "", `{"username":"nobody","password":"password123"}`, 401)

	second := a.call("POST", "/auth/refresh", "", body(first), 200)["refresh_token"].(string)
	// Reusing a spent token revokes the whole login, including its replacement.
	a.call("POST", "/auth/refresh", "", body(first), 401)
	a.call("POST", "/auth/refresh", "", body(second), 401)

	third := a.call("POST", "/auth/login", "", `{"username":"amy","password":"password123"}`, 200)["refresh_token"].(string)
	a.call("POST", "/auth/logout", "", body(third), 204)
	a.call("POST", "/auth/refresh", "", body(third), 401)
}

func TestBadAccessTokensAndAccountOwnership(t *testing.T) {
	a := newAPI(t)
	amyID, amy, refresh := a.signup("amy")
	_, bo, _ := a.signup("bob")

	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: amyID, ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
	}).SignedString(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"garbage", expired, amy + "x"} {
		a.call("DELETE", "/users/"+amyID, token, "", 401)
	}

	a.call("DELETE", "/users/"+amyID, bo, "", 403)
	a.call("DELETE", "/users/"+amyID, amy, "", 204)
	a.call("POST", "/posts", amy, `{"title":"t","content":"c"}`, 401)
	a.call("POST", "/auth/refresh", "", `{"refresh_token":"`+refresh+`"}`, 401)
}
