package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// Error messages of the request outcome table. The set is closed.
const (
	msgInvalidJSON      = "invalid JSON body"
	msgNotObject        = "request body must be a JSON object"
	msgTitleNotString   = "title must be a string"
	msgCompletedNotBool = "completed must be a boolean"
	msgTitleRequired    = "title is required"
	msgTitleEmpty       = "title must not be empty"
	msgNotFound         = "todo not found"
)

// todoRequest is the decoded body of a POST or PATCH request. A nil field is
// absent: the member was missing or held JSON null. Unknown members are
// ignored and key matching is the encoding/json default.
type todoRequest struct {
	Title     *string `json:"title"`
	Completed *bool   `json:"completed"`
}

// todoHandlers serves the five todo routes over one store.
type todoHandlers struct {
	store *store
}

// writeError writes the JSON error body {"error": msg} with the given status.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// Sentinel errors of decodeRequest. Each Error() text is the outcome-table
// message the handler writes back.
var (
	errInvalidJSON      = errors.New(msgInvalidJSON)
	errNotObject        = errors.New(msgNotObject)
	errTitleNotString   = errors.New(msgTitleNotString)
	errCompletedNotBool = errors.New(msgCompletedNotBool)
)

// decodeRequest reads the whole body and decodes it into a todoRequest. On
// failure it returns the sentinel error of the first failing check, in order:
// one valid JSON value, an object, then the earliest wrong-typed known member.
// A nil error means the body decoded cleanly.
func decodeRequest(body io.Reader) (todoRequest, error) {
	var req todoRequest
	b, err := io.ReadAll(body)
	if err != nil || !json.Valid(b) {
		return req, errInvalidJSON
	}
	if trimmed := bytes.TrimLeft(b, " \t\r\n"); trimmed[0] != '{' {
		return req, errNotObject
	}
	if err := json.Unmarshal(b, &req); err != nil {
		return req, typeError(err)
	}
	return req, nil
}

// typeError maps an Unmarshal error to its outcome-table sentinel: the
// wrong-type error of the member a *json.UnmarshalTypeError names, or the
// malformed-body error for any other error.
func typeError(err error) error {
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) {
		switch te.Field {
		case "title":
			return errTitleNotString
		case "completed":
			return errCompletedNotBool
		}
	}
	return errInvalidJSON
}

// create handles POST /todos (rows P1 to P7).
func (h *todoHandlers) create(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequest(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Title == nil {
		writeError(w, http.StatusBadRequest, msgTitleRequired)
		return
	}
	title := strings.TrimSpace(*req.Title)
	if title == "" {
		writeError(w, http.StatusBadRequest, msgTitleEmpty)
		return
	}
	completed := req.Completed != nil && *req.Completed
	t := h.store.create(title, completed)
	w.Header().Set("Location", "/todos/"+t.ID)
	writeJSON(w, http.StatusCreated, t)
}

// list handles GET /todos (row L1).
func (h *todoHandlers) list(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.store.list())
}

// get handles GET /todos/{id} (rows G1 and G2).
func (h *todoHandlers) get(w http.ResponseWriter, r *http.Request) {
	t, ok := h.store.get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, msgNotFound)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// patch handles PATCH /todos/{id} (rows U1 to U9). An unknown id is answered
// before the body is read.
func (h *todoHandlers) patch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := h.store.get(id); !ok {
		writeError(w, http.StatusNotFound, msgNotFound)
		return
	}
	req, err := decodeRequest(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p := todoPatch{Completed: req.Completed}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			writeError(w, http.StatusBadRequest, msgTitleEmpty)
			return
		}
		p.Title = &title
	}
	t, ok := h.store.update(id, p)
	if !ok {
		writeError(w, http.StatusNotFound, msgNotFound)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// remove handles DELETE /todos/{id} (rows D1 and D2). A 204 carries no body
// and no Content-Type.
func (h *todoHandlers) remove(w http.ResponseWriter, r *http.Request) {
	if !h.store.delete(r.PathValue("id")) {
		writeError(w, http.StatusNotFound, msgNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
