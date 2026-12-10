package handler

import (
	"bytes"
	"encoding/json"
	"lesson5/internal/broker"
	"lesson5/internal/repository"
	"lesson5/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// setupRouter tạo router thật với dữ liệu lưu trong RAM, không cần database hay RabbitMQ.
func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	userService := service.NewUserService(repository.NewInMemoryUserRepository(), broker.NewMemoryBroker())
	h := NewUserHandler(userService)

	r := gin.New()
	r.GET("/users", h.GetAllUsers)
	r.POST("/users", h.CreateUser)
	r.GET("/users/:uuid", h.GetUserByUUID)
	r.PUT("/users/:uuid", h.UpdateUser)
	r.DELETE("/users/:uuid", h.DeleteUser)
	return r
}

// sendRequest gửi request giả tới router và trả về response đã ghi lại.
func sendRequest(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// decodeBody đọc JSON trong response thành map.
func decodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response không phải JSON: %v (%s)", err, w.Body.String())
	}
	return body
}

const validUser = `{"name":"Nguyen Van A","email":"a@example.com","age":20,"password":"matkhau123","status":1,"level":1}`

func TestCreateUser_Returns201WithoutPassword(t *testing.T) {
	r := setupRouter()

	w := sendRequest(r, http.MethodPost, "/users", validUser)
	if w.Code != http.StatusCreated {
		t.Fatalf("muốn status 201, nhận được %d: %s", w.Code, w.Body.String())
	}

	data := decodeBody(t, w)["data"].(map[string]any)
	if data["uuid"] == "" {
		t.Error("response phải có uuid")
	}
	if _, ok := data["password"]; ok {
		t.Error("response không được chứa mật khẩu")
	}
	if bytes.Contains(w.Body.Bytes(), []byte("matkhau123")) {
		t.Error("mật khẩu bị lộ trong response")
	}
}

func TestCreateUser_ValidationError(t *testing.T) {
	r := setupRouter()

	w := sendRequest(r, http.MethodPost, "/users", `{"name":"","email":"sai-email","age":10,"password":"123","status":1,"level":1}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("muốn status 400, nhận được %d", w.Code)
	}

	fieldErrors := decodeBody(t, w)["error"].(map[string]any)
	for _, field := range []string{"name", "email", "age", "password"} {
		if _, ok := fieldErrors[field]; !ok {
			t.Errorf("thiếu thông báo lỗi cho trường %q: %v", field, fieldErrors)
		}
	}
}

func TestCreateUser_DuplicateEmailReturns409(t *testing.T) {
	r := setupRouter()
	sendRequest(r, http.MethodPost, "/users", validUser)

	w := sendRequest(r, http.MethodPost, "/users", validUser)
	if w.Code != http.StatusConflict {
		t.Fatalf("muốn status 409, nhận được %d", w.Code)
	}
}

func TestGetUser_InvalidUUIDReturns400(t *testing.T) {
	r := setupRouter()

	w := sendRequest(r, http.MethodGet, "/users/khong-phai-uuid", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("muốn status 400, nhận được %d", w.Code)
	}
}

func TestGetUser_NotFoundReturns404(t *testing.T) {
	r := setupRouter()

	w := sendRequest(r, http.MethodGet, "/users/3fa85f64-5717-4562-b3fc-2c963f66afa6", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("muốn status 404, nhận được %d", w.Code)
	}
}

// TestUserCRUDFlow chạy đủ một vòng: tạo -> xem -> sửa -> xóa -> xem lại.
func TestUserCRUDFlow(t *testing.T) {
	r := setupRouter()

	// Tạo
	w := sendRequest(r, http.MethodPost, "/users", validUser)
	id := decodeBody(t, w)["data"].(map[string]any)["uuid"].(string)

	// Xem danh sách
	w = sendRequest(r, http.MethodGet, "/users", "")
	if users := decodeBody(t, w)["data"].([]any); len(users) != 1 {
		t.Fatalf("muốn 1 người dùng, nhận được %d", len(users))
	}

	// Sửa
	w = sendRequest(r, http.MethodPut, "/users/"+id, `{"name":"Nguyen Van B","email":"b@example.com","age":30,"status":2,"level":2}`)
	if w.Code != http.StatusOK {
		t.Fatalf("sửa: muốn status 200, nhận được %d: %s", w.Code, w.Body.String())
	}
	if name := decodeBody(t, w)["data"].(map[string]any)["name"]; name != "Nguyen Van B" {
		t.Errorf("tên chưa được cập nhật: %v", name)
	}

	// Xóa
	w = sendRequest(r, http.MethodDelete, "/users/"+id, "")
	if w.Code != http.StatusNoContent || w.Body.Len() != 0 {
		t.Fatalf("xóa: muốn status 204 và body rỗng, nhận được %d: %q", w.Code, w.Body.String())
	}

	// Xem lại sau khi xóa
	w = sendRequest(r, http.MethodGet, "/users/"+id, "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("sau khi xóa: muốn status 404, nhận được %d", w.Code)
	}
}
