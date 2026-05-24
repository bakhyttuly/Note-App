package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func performJSONRequest(handler gin.HandlerFunc, method, path, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Handle(method, path, handler)

	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	return recorder
}

func TestRegisterInvalidJSON(t *testing.T) {
	response := performJSONRequest(Register, http.MethodPost, "/register", "{")

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestRegisterRequiresUsernameAndPassword(t *testing.T) {
	response := performJSONRequest(Register, http.MethodPost, "/register", `{"username":"student"}`)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestLoginInvalidJSON(t *testing.T) {
	response := performJSONRequest(Login, http.MethodPost, "/login", "{")

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestLoginRequiresUsernameAndPassword(t *testing.T) {
	response := performJSONRequest(Login, http.MethodPost, "/login", `{"password":"secret"}`)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestCreateCategoryInvalidJSON(t *testing.T) {
	response := performJSONRequest(CreateCategory, http.MethodPost, "/categories", "{")

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestCreateCategoryRequiresName(t *testing.T) {
	response := performJSONRequest(CreateCategory, http.MethodPost, "/categories", `{}`)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestCreateNoteInvalidJSON(t *testing.T) {
	response := performJSONRequest(CreateNote, http.MethodPost, "/notes", "{")

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestCreateNoteRequiresTitleAndContent(t *testing.T) {
	response := performJSONRequest(CreateNote, http.MethodPost, "/notes", `{"title":"Exam","category_id":1}`)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestCreateNoteRequiresCategoryID(t *testing.T) {
	response := performJSONRequest(CreateNote, http.MethodPost, "/notes", `{"title":"Exam","content":"Prepare demo"}`)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestSearchNotesRequiresQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/notes/search", SearchNotes)

	req := httptest.NewRequest(http.MethodGet, "/notes/search", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}
