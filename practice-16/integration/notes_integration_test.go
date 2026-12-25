package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"practice-16/internal/db"
	"practice-16/internal/httpapi"
	"practice-16/internal/models"
	"practice-16/internal/repo"
	"practice-16/internal/service"
)

func setupSuite(t *testing.T) (*httptest.Server, *sql.DB) {
	t.Helper()
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN not set (use `make up` and `make test`)")
	}

	dbx, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, dbx.Ping())
	db.MustApplyMigrations(dbx)

	_, err = dbx.Exec(`TRUNCATE TABLE notes RESTART IDENTITY`)
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = dbx.Exec(`TRUNCATE TABLE notes RESTART IDENTITY`)
		_ = dbx.Close()
	})

	gin.SetMode(gin.TestMode)
	r := gin.New()
	svc := service.Service{Notes: repo.NoteRepo{DB: dbx}}
	httpapi.Router{Svc: &svc}.Register(r)

	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv, dbx
}

func TestNotesCRUDIntegration(t *testing.T) {
	srv, _ := setupSuite(t)

	// 1. Create -> 201
	resp, err := http.Post(srv.URL+"/notes", "application/json",
		bytes.NewBufferString(`{"title":"Hello","content":"World"}`))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var created models.Note
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	require.NotZero(t, created.ID)
	assert.Equal(t, "Hello", created.Title)

	// 2. Get -> 200
	respGet, err := http.Get(fmt.Sprintf("%s/notes/%d", srv.URL, created.ID))
	require.NoError(t, err)
	defer respGet.Body.Close()
	require.Equal(t, http.StatusOK, respGet.StatusCode)

	// 3. Patch -> 200
	reqPatch, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("%s/notes/%d", srv.URL, created.ID),
		bytes.NewBufferString(`{"title":"Updated"}`))
	require.NoError(t, err)
	reqPatch.Header.Set("Content-Type", "application/json")
	respPatch, err := http.DefaultClient.Do(reqPatch)
	require.NoError(t, err)
	defer respPatch.Body.Close()
	require.Equal(t, http.StatusOK, respPatch.StatusCode)

	var updated models.Note
	require.NoError(t, json.NewDecoder(respPatch.Body).Decode(&updated))
	assert.Equal(t, "Updated", updated.Title)
	assert.Equal(t, "World", updated.Content)

	// 4. Delete -> 204
	reqDel, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/notes/%d", srv.URL, created.ID), nil)
	require.NoError(t, err)
	respDel, err := http.DefaultClient.Do(reqDel)
	require.NoError(t, err)
	defer respDel.Body.Close()
	require.Equal(t, http.StatusNoContent, respDel.StatusCode)

	// 5. Get after delete -> 404
	resp404, err := http.Get(fmt.Sprintf("%s/notes/%d", srv.URL, created.ID))
	require.NoError(t, err)
	defer resp404.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp404.StatusCode)
}

func TestNotesValidationAndBadJSON(t *testing.T) {
	srv, _ := setupSuite(t)

	respBadJSON, err := http.Post(srv.URL+"/notes", "application/json", bytes.NewBufferString(`{bad`))
	require.NoError(t, err)
	defer respBadJSON.Body.Close()
	assert.Equal(t, http.StatusBadRequest, respBadJSON.StatusCode)

	respEmpty, err := http.Post(srv.URL+"/notes", "application/json", bytes.NewBufferString(`{"title":"","content":""}`))
	require.NoError(t, err)
	defer respEmpty.Body.Close()
	assert.Equal(t, http.StatusBadRequest, respEmpty.StatusCode)
}
