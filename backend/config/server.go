//go:build !android

package config

// Server-only background AI music curation settings (never exposed to clients).
var (
	GeminiAPIKey    = getString("GEMINI_API_KEY", "")
	GeminiModel     = getString("GEMINI_MODEL", "gemini-2.5-flash")
	OpenAIAPIKey    = getString("OPENAI_API_KEY", "")
	OpenAIBaseURL   = getString("OPENAI_BASE_URL", "https://api.openai.com/v1")
	OpenAIModel     = getString("OPENAI_MODEL", "gpt-4o-mini")
	AIRatePerMinute = getInt("AI_RATE_PER_MINUTE", 12)
)
