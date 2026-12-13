package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/amirrezakm/zeroone/internal/xray"
)

func (s *Server) userDeployment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	cfg, ok := s.currentConfig(w)
	if !ok {
		return
	}
	var input struct {
		Email    string `json:"email"`
		Revision string `json:"revision"`
	}
	if r.Method == http.MethodPost {
		if !s.allowApply {
			s.fail(w, 403, errors.New("apply is disabled"))
			return
		}
		if json.NewDecoder(r.Body).Decode(&input) != nil || input.Revision == "" {
			s.fail(w, 400, errors.New("deployment preview required"))
			return
		}
	} else {
		input.Email = r.URL.Query().Get("email")
	}
	plan, err := (xray.Manager{}).Service(r.Context(), cfg, input.Email, input.Revision)
	if input.Revision != "" {
		s.recordAudit(s.actor(r), "user.deploy", input.Email, map[string]any{"success": err == nil, "changes": plan.Changes})
	}
	if err != nil {
		s.fail(w, 409, err)
		return
	}
	s.write(w, plan)
}
