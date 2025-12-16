package services

import (
	"context"

	"go.uber.org/fx"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/em-jones/job-finder/v2/internal/olly"
	"github.com/em-jones/job-finder/v2/internal/recruiter"
)

type Agent interface {
	CreateCoverLetterFrom(job *recruiter.Job) (string, error)
}

type ClaudAgent struct {
	anthropic.Client
	Log olly.AppLogger
}

func (a *ClaudAgent) Init() error {
	// Initialization logic for Claude Agent
	return nil
}

func NewClaudeAgent(lc fx.Lifecycle, log *olly.AppLogger) *ClaudAgent {
	agt := &ClaudAgent{
		Client: anthropic.NewClient(),
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("Starting Claude Agent")
			if err := agt.Init(); err != nil {
				log.Error("Failed to initialize Claude Agent")
				return err
			}
			return nil
		},
	})

	return agt
}

func (a *ClaudAgent) CreateCoverLetterFrom(job *recruiter.Job) (string, error) {
	// Implementation to create a cover letter using Claude API
	return "Generated Cover Letter", nil
}
