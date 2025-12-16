package agency

import (
	"go.uber.org/fx"

	"github.com/em-jones/job-finder/v2/internal/recruiter"
	"github.com/em-jones/job-finder/v2/internal/services"
)

var (
	app = fx.New()
)

func NewCoverLetterDrafter(lc fx.Lifecycle, client *services.Agent) *recruiter.CoverLetterDrafter {
	return nil
}

type Agency struct {
	app *fx.App
}

func Run(a *Agency) {
	a.app.Run()
}
