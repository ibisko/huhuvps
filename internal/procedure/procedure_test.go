package procedure

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestKebab(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"list", "list"},
		{"tsRouter", "ts-router"},
		{"postFormData", "post-form-data"},
		{"s3Upload", "s3-upload"},
	}
	for _, tt := range tests {
		if got := kebab(tt.in); got != tt.want {
			t.Errorf("kebab(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestAbs(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		in, want string
		ok       bool
	}{
		{"/a", "/a", true},
		{"a", "a", false},
		{"~", home, true},
		{"~/x", filepath.Join(home, "x"), true},
		{"~user", "~user", false},
	}
	for _, tt := range tests {
		if got, ok := abs(tt.in); got != tt.want || ok != tt.ok {
			t.Errorf("abs(%q) = %q, %v; want %q, %v", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

// TestMount 验证子树的 key 转成 kebab-case 的路径，以及 abs tag 的校验。
func TestMount(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	type req struct {
		Path string `json:"path" abs:""`
	}
	g := gin.New()
	Mount(&g.RouterGroup, Tree{"tsRouter": Tree{"ping": Post(func(req) (struct{}, error) {
		return struct{}{}, nil
	})}})

	tests := []struct {
		body     string
		code     int
		response string
	}{
		{`{"path":"~/x"}`, http.StatusOK, "{}"},
		{`{"path":"x"}`, http.StatusBadRequest, `{"error":"path must be an absolute path"}`},
	}
	for _, tt := range tests {
		r := httptest.NewRequest(http.MethodPost, "/ts-router/ping", strings.NewReader(tt.body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		g.ServeHTTP(w, r)
		if w.Code != tt.code || w.Body.String() != tt.response {
			t.Errorf("%s: got %d %s, want %d %s", tt.body, w.Code, w.Body.String(), tt.code, tt.response)
		}
	}
}

// TestMountNilNode 验证写了 nil 的节点在挂载时 panic，而不是被静默跳过。
func TestMountNilNode(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	defer func() {
		const want = "procedure: node 'fs' must be Tree or Route"
		if got, _ := recover().(string); got != want {
			t.Errorf("recover() = %q, want %q", got, want)
		}
	}()
	Mount(&gin.New().RouterGroup, Tree{"fs": nil})
}
