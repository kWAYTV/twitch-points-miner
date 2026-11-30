package dashboard

import "net/http"

// handleOverview answers with the total balance of every streamer over the
// window, and how much each of them gained in it.
func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	span, ok := windowFor(r.URL.Query().Get("range"), s.store.now().UnixMilli())
	if !ok {
		http.Error(w, "range must be one of 24h, 7d, 30d, all", http.StatusBadRequest)
		return
	}
	list := s.store.Streamers()
	histories := make([]channelHistory, 0, len(list))
	for _, info := range list {
		points, previous, err := s.store.Points(info.Name, span.since)
		if err != nil {
			http.Error(w, "failed to read points", http.StatusInternalServerError)
			return
		}
		histories = append(histories, historyOf(info, points, previous))
	}
	writeJSON(w, r, overviewOf(span, histories))
}
