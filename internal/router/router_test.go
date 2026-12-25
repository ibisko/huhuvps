package router_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/ibisko/huhuvps/internal/router"
)

// 这里故意写字面量而不是用 router 包里的常量：URL 是对外的约定，它变了测试就应该失败。
const (
	api = "/api/v1"
	fs  = api + "/fs/"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard // Setup 里的 gin.Logger 不往测试输出里打日志
	os.Exit(m.Run())
}

// do 发一个带 token 的请求，返回记录下来的响应。
func do(r http.Handler, method, url, body, contentType string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer t")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// TestFsRoutes 按顺序走一遍 POST 接口：每一步既检查响应，也为后面的步骤准备文件。
func TestFsRoutes(t *testing.T) {
	r := router.Setup("t", router.Server)
	dir := t.TempDir()
	group, err := user.LookupGroupId(strconv.Itoa(os.Getgid()))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		route, body string
		code        int
		contains    string
	}{
		{"list", `{"path":"` + dir + `"}`, 200, `"total":0,"data":[]`},
		{"list", `{"path":"` + dir + `","skip":-1}`, 400, "skip and take must be non-negative"},
		{"list", `{"path":"nope"}`, 400, "path must be an absolute path"},
		{"write", `{"path":"` + dir + `/a.txt","content":"hello"}`, 200, `"path":"` + dir + `/a.txt"`},
		{"replace", `{"path":"` + dir + `/a.txt","old":"l","new":"ll"}`, 200, `"count":2`},
		{"replace", `{"path":"` + dir + `/a.txt","old":""}`, 400, "old is required"},
		{"rename", `{"path":"` + dir + `/a.txt","name":"b.txt"}`, 200, `"path":"` + dir + `/b.txt"`},
		{"rename", `{"path":"` + dir + `/b.txt","name":""}`, 400, "name is required"},
		{"copy", `{"path":"` + dir + `/b.txt","target":"` + dir + `/c.txt"}`, 200, `"path":"` + dir + `/c.txt"`},
		{"mkdir", `{"path":"` + dir + `/d"}`, 200, `"path":"` + dir + `/d"`},
		{"move", `{"path":"` + dir + `/d","target":"` + dir + `/e"}`, 200, `"path":"` + dir + `/e"`},
		{"chown", `{"path":"` + dir + `/e","group":"` + group.Name + `"}`, 200, `"path":"` + dir + `/e"`},
		{"chown", `{"path":"` + dir + `/e"}`, 400, "owner or group is required"},
		{"delete", `{"path":"` + dir + `/e"}`, 200, `"path":"` + dir + `/e"`},
	}
	for _, tt := range tests {
		w := do(r, http.MethodPost, fs+tt.route, tt.body, "application/json")
		if w.Code != tt.code || !strings.Contains(w.Body.String(), tt.contains) {
			t.Errorf("%s: got %d %s, want %d containing %s", tt.route, w.Code, w.Body.String(), tt.code, tt.contains)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "b.txt")); string(got) != "hellllo" {
		t.Errorf("replace: b.txt = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "e")); !os.IsNotExist(err) {
		t.Errorf("delete: e still exists (%v)", err)
	}
}

// TestView 验证 view 是 GET，参数走 query，返回的是文件内容本身。
func TestView(t *testing.T) {
	r := router.Setup("t", router.Server)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "v.txt"), []byte("view me"), 0o644); err != nil {
		t.Fatal(err)
	}

	file := do(r, http.MethodGet, fs+"view?path="+filepath.Join(dir, "v.txt"), "", "")
	if file.Code != http.StatusOK || file.Body.String() != "view me" {
		t.Errorf("file: got %d %q, want %d and \"view me\"", file.Code, file.Body.String(), http.StatusOK)
	}
	directory := do(r, http.MethodGet, fs+"view?path="+dir, "", "")
	if directory.Code != http.StatusBadRequest {
		t.Errorf("dir: got %d %s, want %d", directory.Code, directory.Body.String(), http.StatusBadRequest)
	}
}

// TestUpload 验证 upload 收的是 multipart 表单，文件被存到 path 指定的目录下。
func TestUpload(t *testing.T) {
	r := router.Setup("t", router.Server)
	dir := t.TempDir()

	const boundary = "huhuvpsboundary"
	body := "--" + boundary + "\r\n" +
		`Content-Disposition: form-data; name="path"` + "\r\n\r\n" + dir + "\r\n" +
		"--" + boundary + "\r\n" +
		`Content-Disposition: form-data; name="file"; filename="x.txt"` + "\r\n" +
		"Content-Type: text/plain\r\n\r\nuploaded\r\n" +
		"--" + boundary + "--\r\n"
	w := do(r, http.MethodPost, fs+"upload", body, "multipart/form-data; boundary="+boundary)
	if want := `"path":"` + filepath.Join(dir, "x.txt") + `"`; w.Code != http.StatusOK || !strings.Contains(w.Body.String(), want) {
		t.Errorf("got %d %s, want %d containing %s", w.Code, w.Body.String(), http.StatusOK, want)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "x.txt")); err != nil || string(got) != "uploaded" {
		t.Errorf("x.txt = %q, %v", got, err)
	}
}

// TestAuth 验证带对 token 才能访问，没带 token 时返回 401。
func TestAuth(t *testing.T) {
	r := router.Setup("t", router.Server)

	if w := do(r, http.MethodGet, api+"/health", "", ""); w.Code != http.StatusOK {
		t.Errorf("with token: got %d, want %d", w.Code, http.StatusOK)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, api+"/health", nil))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("without token: got %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

// TestCORSPreflight 验证预检请求不经过鉴权，直接返回 204 并带上跨域头。
func TestCORSPreflight(t *testing.T) {
	r := router.Setup("t", router.Server)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodOptions, fs+"list", nil))
	if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("got %d %q, want %d and \"*\"", w.Code, w.Header().Get("Access-Control-Allow-Origin"), http.StatusNoContent)
	}
}
