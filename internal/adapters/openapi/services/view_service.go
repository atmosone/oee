package services

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/queries"
	"github.com/atmosone/oee/internal/views"
	"github.com/atmosone/oee/internal/views/timelines"
	"github.com/atmosone/oee/pkg/openapi"
)

type ViewService struct {
	logger *slog.Logger
	app    cqrs.QueryHandler
}

func NewViewService(logger *slog.Logger, app cqrs.QueryHandler) *ViewService {
	return &ViewService{logger: logger, app: app}
}

// CurrentInterval implements [openapi.ServerInterface].
func (s *ViewService) CurrentInterval(w http.ResponseWriter, r *http.Request, params openapi.CurrentIntervalParams) {
	res, err := s.app.HandleQuery(r.Context(), queries.CurrentIntervalQuery{
		CurrentIntervalParams: params,
	})
	if err != nil {
		if errors.Is(err, queries.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		s.logger.Error("failed to read", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// CurrentIntervalsList implements [openapi.ServerInterface].
func (s *ViewService) CurrentIntervalsList(w http.ResponseWriter, r *http.Request) {
	res, err := s.app.HandleQuery(r.Context(), queries.CurrentIntervalsListQuery{})
	if err != nil {
		s.logger.Error("failed to read", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// CurrentWorkshift implements [openapi.ServerInterface].
func (s *ViewService) CurrentWorkshift(w http.ResponseWriter, r *http.Request) {
	res, err := s.app.HandleQuery(r.Context(), queries.CurrentWorkshiftQuery{})
	if err != nil {
		if errors.Is(err, queries.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		s.logger.Error("failed to read", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// LineTopology implements [openapi.ServerInterface].
func (s *ViewService) LineTopology(w http.ResponseWriter, r *http.Request, params openapi.LineTopologyParams) {
	res, err := s.app.HandleQuery(r.Context(), queries.LineTopologyQuery{
		LineTopologyParams: params,
	})
	if err != nil {
		s.logger.Error("failed to read", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// LinesList implements [openapi.ServerInterface].
func (s *ViewService) LinesList(w http.ResponseWriter, r *http.Request) {
	res, err := s.app.HandleQuery(r.Context(), queries.LinesListQuery{})
	if err != nil {
		s.logger.Error("failed to read", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// UnqualifiedDowntimes implements [openapi.ServerInterface].
func (s *ViewService) UnqualifiedDowntimes(w http.ResponseWriter, r *http.Request, params openapi.UnqualifiedDowntimesParams) {
	res, err := s.app.HandleQuery(r.Context(), queries.UnqualifiedDowntimesQuery{
		WorkshiftID: params.WorkshiftId,
		EquipmentID: params.EquipmetId,
	})
	if err != nil {
		s.logger.Error("failed to read", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	data := res.([]views.UnqualifiedDowntime)
	payload := make([]openapi.UnqualifiedDowntime, len(data))
	for i, item := range data {
		payload[i] = openapi.UnqualifiedDowntime{
			Id:         item.ID,
			StartedAt:  item.StartedAt,
			FinishedAt: item.FinishedAt,
			Duration:   item.Duration.String(),
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(payload)
}

// EquipmentSpecifications implements [openapi.ServerInterface].
func (s *ViewService) EquipmentSpecifications(w http.ResponseWriter, r *http.Request, params openapi.EquipmentSpecificationsParams) {
	res, err := s.app.HandleQuery(r.Context(), queries.EquipmentSpecificationsQuery{
		EquipmentID: params.EquipmentId,
	})
	if err != nil {
		s.logger.Error("failed to read", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// WorkshiftList implements [openapi.ServerInterface].
func (s *ViewService) WorkshiftList(w http.ResponseWriter, r *http.Request, params openapi.WorkshiftListParams) {
	res, err := s.app.HandleQuery(r.Context(), queries.WorkshiftsListQuery{
		Start: params.Start.UTC(),
		End:   params.End.UTC(),
	})
	if err != nil {
		s.logger.Error("failed to read", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// LineMetrics implements [openapi.ServerInterface].
func (s *ViewService) LineMetrics(w http.ResponseWriter, r *http.Request, params openapi.LineMetricsParams) {
	res, err := s.app.HandleQuery(r.Context(), queries.LineMetricsQuery{
		LineID:      params.LineId,
		WorkshiftID: *params.WorkshiftId,
	})
	if err != nil {
		s.logger.Error("failed to read", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// WorkshiftTimeline implements [openapi.ServerInterface].
func (s *ViewService) WorkshiftTimeline(w http.ResponseWriter, r *http.Request, params openapi.WorkshiftTimelineParams) {
	res, err := s.app.HandleQuery(r.Context(), queries.WorkshiftTimelineQuery{
		WorkshiftID: params.WorkshiftId,
		LineID:      params.LineId,
	})
	if err != nil {
		s.logger.Error("failed to read", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res.(timelines.Timeline).ToOpenAPI(time.Now()))
}
