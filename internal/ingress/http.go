package ingress

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"
	"record-sync/internal/dispatcher"
	"record-sync/internal/models"
)

// HTTPServer exposes a minimal ingress API for submitting sync events.
type HTTPServer struct {
	dispatcher *dispatcher.Dispatcher
	logger     *zap.Logger
}

// NewHTTPServer constructs an ingress HTTP handler set.
func NewHTTPServer(dispatcher *dispatcher.Dispatcher, logger *zap.Logger) *HTTPServer {
	return &HTTPServer{dispatcher: dispatcher, logger: logger}
}

// Handler returns the root HTTP handler with all routes mounted.
func (s *HTTPServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/sync", s.handleSync)
	return mux
}

type syncRequest struct {
	RecordID string                 `json:"record_id"`
	Version  int64                  `json:"version"`
	Provider string                 `json:"provider"`
	Action   string                 `json:"action"`
	Payload  map[string]interface{} `json:"payload"`
}

type syncResponse struct {
	Status string `json:"status"`
}

func (s *HTTPServer) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *HTTPServer) handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req syncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	event := &models.SyncEvent{
		RecordID: req.RecordID,
		Version:  req.Version,
		Provider: req.Provider,
		Action:   models.Action(req.Action),
		Payload:  req.Payload,
	}

	s.dispatcher.Submit(event)
	s.logger.Info("sync request accepted", zap.String("record_id", event.RecordID), zap.String("provider", event.Provider), zap.String("action", string(event.Action)))
	writeJSON(w, http.StatusAccepted, syncResponse{Status: "accepted"})
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
