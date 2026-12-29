//go:build !android

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"nova/backend/ai"
	"nova/backend/config"
)

var (
	aiLimiter     = newIPRateLimiter(time.Minute, config.AIRatePerMinute, config.RateLimitMaxEntries)
	aiRecommender = ai.NewRecommender(ai.Config{
		GeminiAPIKey:  config.GeminiAPIKey,
		GeminiModel:   config.GeminiModel,
		OpenAIAPIKey:  config.OpenAIAPIKey,
		OpenAIBaseURL: config.OpenAIBaseURL,
		OpenAIModel:   config.OpenAIModel,
	})
)

func main() {
	go startHeartbeatTicker()
	go startPresenceSweeper()

	mux := http.NewServeMux()

	// REST endpoints
	mux.HandleFunc("GET /{$}", handleRoot)
	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /api/time", handleTime)
	mux.HandleFunc("POST /api/parties", handleCreateParty)
	mux.HandleFunc("POST /api/parties/{code}/join", handleJoinParty)
	mux.HandleFunc("GET /api/parties/{code}", handleGetParty)
	mux.HandleFunc("GET /api/parties/{code}/preview", handlePreviewParty)
	mux.HandleFunc("POST /api/parties/{code}/leave", handleLeaveParty)

	// Open-app counter & background AI taste curator
	mux.HandleFunc("POST /api/presence", handlePresence)
	mux.HandleFunc("GET /api/stats/live", handleLiveStats)
	mux.HandleFunc("GET /api/stats/live/badge.svg", handleLiveBadge)
	mux.HandleFunc("POST /api/ai/recommend", handleAIRecommend)

	// Web invite endpoint
	mux.HandleFunc("GET /invite/{code}", handleInviteLanding)

	// WebSocket endpoint
	mux.HandleFunc("GET /ws/parties/{code}", handleWebSocket)

	handler := corsMiddleware(mux)

	addr := fmt.Sprintf("0.0.0.0:%d", config.Port)
	log.Printf("Nova Listen Together (Go) starting on %s...", addr)
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server stopped: %v", err)
	}
}

// handleAIRecommend accepts compact background listener taste signatures and returns AI-curated
// music discovery queries using server-only credentials (never exposed to users).
func handleAIRecommend(w http.ResponseWriter, r *http.Request) {
	if !aiLimiter.Allow(clientIP(r)) {
		jsonError(w, http.StatusTooManyRequests, "rate_limited", "Too many recommendation requests.")
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && !config.IsAllowedOrigin(origin) {
		jsonError(w, http.StatusForbidden, "origin_not_allowed", "Origin not allowed.")
		return
	}
	var req ai.RecommendRequest
	if !decodeJSONBody(w, r, &req) {
		return
	}
	if !aiRecommender.Enabled() {
		jsonResponse(w, http.StatusOK, ai.RecommendResponse{
			Enabled: false,
			Queries: []string{},
			Artists: []string{},
		})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	resp, err := aiRecommender.Recommend(ctx, req)
	if err != nil {
		log.Printf("ai recommend error: %v", err)
		jsonResponse(w, http.StatusOK, ai.RecommendResponse{
			Enabled: false,
			Queries: []string{},
			Artists: []string{},
		})
		return
	}
	jsonResponse(w, http.StatusOK, resp)
}
