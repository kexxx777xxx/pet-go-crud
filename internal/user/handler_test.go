package user

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupRouter(store *Store) *gin.Engine {
	r := gin.New()
	h := NewHandler(store)

	SetupRouter(r, h)

	return r
}

// do шле JSON-запит через роутер і повертає recorder з відповіддю.
func do(r *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		buf = *bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req) // ганяємо через реальний роутер — без підняття сокета
	return w
}

func TestHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       any
		wantStatus int
	}{
		{"ok", UserInput{Name: "Ada", Email: "ada@example.com"}, http.StatusCreated},
		{"missing name", map[string]string{"email": "a@a.com"}, http.StatusBadRequest},
		{"bad email", UserInput{Name: "Ada", Email: "not-an-email"}, http.StatusBadRequest},
		{"empty body", nil, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewStore()
			r := setupRouter(store)
			w := do(r, http.MethodPost, "/users", tt.body)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", w.Code, tt.wantStatus, w.Body)
			}
			if tt.wantStatus == http.StatusCreated {
				var got User
				if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
					t.Fatalf("bad json: %v", err)
				}
				if got.ID == 0 || got.Name != "Ada" {
					t.Fatalf("unexpected user: %+v", got)
				}
			}
		})
	}
}

func TestHandler_Get(t *testing.T) {
	store := NewStore()
	store.Create(UserInput{Name: "Ada", Email: "ada@example.com"}) // → ID 1
	r := setupRouter(store)

	if w := do(r, http.MethodGet, "/users/1", nil); w.Code != http.StatusOK {
		t.Errorf("existing: got %d, want 200", w.Code)
	}
	if w := do(r, http.MethodGet, "/users/999", nil); w.Code != http.StatusNotFound {
		t.Errorf("missing: got %d, want 404", w.Code)
	}
	if w := do(r, http.MethodGet, "/users/abc", nil); w.Code != http.StatusBadRequest {
		t.Errorf("non-numeric id: got %d, want 400", w.Code) // strconv.Atoi падає → 400
	}
}

func TestHandler_UpdateDelete(t *testing.T) {
	store := NewStore()
	store.Create(UserInput{Name: "Ada", Email: "ada@example.com"})
	r := setupRouter(store)

	// PUT оновлює → 200
	w := do(r, http.MethodPut, "/users/1", UserInput{Name: "Ada L.", Email: "ada.l@example.com"})
	if w.Code != http.StatusOK {
		t.Fatalf("update: got %d, want 200", w.Code)
	}

	// DELETE видаляє → 204 No Content (саме 204, не 200!)
	if w := do(r, http.MethodDelete, "/users/1", nil); w.Code != http.StatusNoContent {
		t.Fatalf("delete: got %d, want 204", w.Code)
	}

	// повторний GET → 404
	if w := do(r, http.MethodGet, "/users/1", nil); w.Code != http.StatusNotFound {
		t.Fatalf("after delete: got %d, want 404", w.Code)
	}
}

func TestHandler_GetCollection(t *testing.T) {
	store := NewStore()
	store.Create(UserInput{Name: "Ada", Email: "ada@example.com"})
	store.Create(UserInput{Name: "Bob", Email: "bob@example.com"})
	r := setupRouter(store)

	w := do(r, http.MethodGet, "/users", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var got []User
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
}

func TestHandler_Delete_Errors(t *testing.T) {
	r := setupRouter(NewStore())

	// нечисловий id → strconv.Atoi падає → 400
	if w := do(r, http.MethodDelete, "/users/abc", nil); w.Code != http.StatusBadRequest {
		t.Errorf("bad id: got %d, want 400", w.Code)
	}
	// неіснуючий id → ErrNotFound → 404
	if w := do(r, http.MethodDelete, "/users/999", nil); w.Code != http.StatusNotFound {
		t.Errorf("missing: got %d, want 404", w.Code)
	}
}

func TestHandler_Update_Errors(t *testing.T) {
	store := NewStore()
	store.Create(UserInput{Name: "Ada", Email: "ada@example.com"}) // → ID 1
	r := setupRouter(store)

	// нечисловий id → 400
	if w := do(r, http.MethodPut, "/users/abc", UserInput{Name: "X", Email: "x@x.com"}); w.Code != http.StatusBadRequest {
		t.Errorf("bad id: got %d, want 400", w.Code)
	}
	// неіснуючий id → 404
	if w := do(r, http.MethodPut, "/users/999", UserInput{Name: "X", Email: "x@x.com"}); w.Code != http.StatusNotFound {
		t.Errorf("missing: got %d, want 404", w.Code)
	}
	// невалідне тіло (немає name) → ShouldBindJSON падає → 400
	if w := do(r, http.MethodPut, "/users/1", map[string]string{"email": "x@x.com"}); w.Code != http.StatusBadRequest {
		t.Errorf("bad body: got %d, want 400", w.Code)
	}
}
