package handler

import (
	"ai-usage-tracker/api/internal/domain"
	"context"
	"net/http"
)

type developerLister interface {
	DeveloperIDs(context.Context) ([]string, error)
}

func (h *Handler) developers(w http.ResponseWriter, r *http.Request) {
	repo, ok := h.repo.(developerLister)
	if !ok {
		http.Error(w, "Lista indisponível", http.StatusNotImplemented)
		return
	}
	ids, err := repo.DeveloperIDs(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	write(w, http.StatusOK, map[string][]string{"items": ids})
}

// Reuse the existing monthly query to keep totals and details in sync.
func (h *Handler) summaryWithEvents(w http.ResponseWriter, id, month string, events []domain.Event) {
	items := make([]domain.EventView, 0, len(events))
	for _, event := range events {
		items = append(items, event.View())
	}
	write(w, http.StatusOK, struct {
		domain.Summary
		Items []domain.EventView `json:"items"`
	}{domain.CalculateSummary(id, month, events), items})
}
