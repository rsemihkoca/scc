// Package config is the service's configuration: one typed struct, read from the environment
// once, in main. A missing required value stops the service at start, not at first use.
package config

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	BriefDatabaseURL string        `env:"BRIEF_DATABASE_URL,required"`      // owner of the brief database
	CRMSenderURL     string        `env:"CRM_SENDER_DATABASE_URL,required"` // read-only role that may read first names (D28)
	CRMDatabaseURL   string        `env:"CRM_DATABASE_URL,required"`        // read-only role on the CRM database
	AnthropicAPIKey  string        `env:"ANTHROPIC_API_KEY"`                // empty: recorded answers are replayed (D18)
	Model            string        `env:"LLM_MODEL" envDefault:"claude-haiku-5-5"`
	TimeZone         string        `env:"USER_TIME_ZONE" envDefault:"Europe/Istanbul"`                                                                                                                                                                                                                                                           // the user's zone (Ayşe)
	RecordingsDir    string        `env:"AI_RECORDINGS_DIR"`                                                                                                                                                                                                                                                                                     // every AI answer is appended here (D18); empty: not recorded
	BriefOwnerURL    string        `env:"BRIEF_OWNER_DATABASE_URL,required"`                                                                                                                                                                                                                                                                     // the brief database's owner: River's migrations at startup
	SMSProviderURL   string        `env:"SMS_PROVIDER_URL,required"`                                                                                                                                                                                                                                                                             // the SMS provider (the mock)
	EmailProviderURL string        `env:"EMAIL_PROVIDER_URL,required"`                                                                                                                                                                                                                                                                           // the email provider (the mock)
	TraceUI          string        `env:"TRACE_UI" envDefault:"http://localhost:3000/explore?schemaVersion=1&panes=%7B%22t%22:%7B%22datasource%22:%22tempo%22,%22queries%22:%5B%7B%22refId%22:%22A%22,%22datasource%22:%7B%22type%22:%22tempo%22,%22uid%22:%22tempo%22%7D,%22queryType%22:%22traceql%22,%22query%22:%22TRACE_ID%22%7D%5D%7D%7D"` // where a trace opens in Grafana (TRACE_ID is replaced)
	TraceEndpoint    string        `env:"TRACE_ENDPOINT"`                                                                                                                                                                                                                                                                                        // OTLP/HTTP endpoint (Grafana LGTM), e.g. lgtm:4318; empty: nothing exported
	SendRate         int           `env:"SEND_RATE_PER_SECOND" envDefault:"100"`                                                                                                                                                                                                                                                                 // per channel, all campaigns together
	AIDailyLimit     int           `env:"AI_DAILY_LIMIT" envDefault:"200"`                                                                                                                                                                                                                                                                       // D25
	AIMonthlyLimit   int           `env:"AI_MONTHLY_LIMIT" envDefault:"2000"`                                                                                                                                                                                                                                                                    // D25
	Port             string        `env:"PORT" envDefault:"8080"`
	ShutdownTimeout  time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
	FillRecordings   bool          `env:"AI_FILL_RECORDINGS"` // with a key: replay what is recorded, ask the model only for the rest
}

// Load reads the configuration from the environment.
func Load() (Config, error) { return env.ParseAs[Config]() }
