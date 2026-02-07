package project

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/yunicot/project-service/internal/app/project"
	"github.com/yunicot/project-service/internal/domain/entity"
	"github.com/yunicot/project-service/pkg/httpx"
)

type Handler struct {
	svc project.Service
}

func Register(r chi.Router, svc project.Service) {
	h := &Handler{svc: svc}

	r.Route(
		"/projects", func(r chi.Router) {
			r.Get("/", h.list)
			r.Post("/", h.create)
			r.Patch("/{id}", h.patch)
			r.Delete("/{id}", h.delete)
		},
	)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	list, err := h.svc.List(ctx, entity.ListParams{})
	if err != nil {
		http.Error(w, "failed to list projects", http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, ListResponse{
		Items: httpx.List(list.Items, CreateResponse),
	})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	in, err := req.ToInput()
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	p, err := h.svc.Create(ctx, *in)
	if err != nil {
		http.Error(w, "failed to create project", http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, p)
}

func (h *Handler) patch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req PatchRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	id, err := uuid.FromBytes([]byte(r.URL.Query().Get("id")))
	if err != nil {
		http.Error(w, "invalid project id", http.StatusBadRequest)
		return
	}

	in, err := req.ToInput()
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	in.ID = id

	p, err := h.svc.Update(ctx, *in)
	if err != nil {
		http.Error(w, "failed to update project", http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id, err := uuid.FromBytes([]byte(r.URL.Query().Get("id")))
	if err != nil {
		http.Error(w, "invalid project id", http.StatusBadRequest)
		return
	}

	err = h.svc.Delete(ctx, id)
	if err != nil {
		http.Error(w, "failed to delete project", http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusNoContent, nil)
}
