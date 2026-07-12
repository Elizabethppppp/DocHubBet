package api_r

import (
	"cmd/internal/roles/service_r"
	"encoding/json"
	"net/http"
)

type RoleHandler struct {
	service *service_r.RoleService
}

func NewRoleHandler(s *service_r.RoleService) *RoleHandler {
	return &RoleHandler{service: s}
}

func (h *RoleHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	roles, err := h.service.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(roles)
}
