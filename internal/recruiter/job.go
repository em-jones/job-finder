package recruiter

type Title string

type Link string

// Valid statuses "Awaiting Cover Letter", "Cover Letter Written", "Applied", "Interviewing"
type Status string

type Job struct {
	Title
	Link
	Status
}

type Metadata map[string]string

type JobResult struct {
	Job
	Metadata
}

type JobLister interface {
	ScrapeJobs() ([]Job, error)
}

type JobScraper interface {
	ScrapeJobDetails(job Job) (map[string]string, error)
}
