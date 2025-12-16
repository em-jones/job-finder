package recruiter

type SessionToken string

// The LinkedInRecruiter
type LinkedInRecruiter struct {
	SessionToken
}

// LinkedInJob represents a job listing from LinkedIn
type LinkedInJob struct {
	Job
}
