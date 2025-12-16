// Description: This file defines the Agency interface for starting recruitment services.
// The should be considered the main entry point/orchestration interface for a job-finder system
package recruiter

type Agency interface {
	StartServices() error
}

type FxAgency struct {
}
