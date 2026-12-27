package notes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreate(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		want       Note
	}{
		{"valid", `{"title":"Read DDIA", "description": "Complete chapter 1"}`, http.StatusCreated,
			Note{ID: 1, Title: "Read DDIA", Description: "Complete chapter 1"}},
		{"no description", `{"title":"Complete Go"}`, http.StatusCreated,
			Note{ID: 1, Title: "Complete Go"}},
		{"bad JSON", `{"title":""`, http.StatusBadRequest, Note{}},
		{"empty title", `{"title":""}`, http.StatusBadRequest, Note{}},
		{"blank title", `{"title":"   "}`, http.StatusBadRequest, Note{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(NewStore())
			req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.wantStatus != http.StatusCreated {
				return
			}

			var got Note
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got != tt.want {
				t.Errorf("note = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestGetNote(t *testing.T) {
	s := NewStore()
	first := s.Create(CreateParams{Title: "first", Description: "a"})
	h := NewHandler(s)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantTitle  string
	}{
		{"existing note", http.MethodGet, fmt.Sprintf("/notes/%d", first.ID), http.StatusOK, "first"},
		{"missing note", http.MethodGet, "/notes/999", http.StatusNotFound, ""},
		{"non-numeric id", http.MethodGet, "/notes/abc", http.StatusBadRequest, ""},
		{"wrong method", http.MethodPut, fmt.Sprintf("/notes/%d", first.ID), http.StatusMethodNotAllowed, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantStatus != http.StatusOK {
				return
			}

			var got Note
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.Title != tt.wantTitle {
				t.Errorf("title = %q, want %q", got.Title, tt.wantTitle)
			}
		})
	}
}
