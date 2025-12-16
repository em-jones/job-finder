package recruiter

// Recruiter defines the interface for a recruiter component
// A recruiter is meant to be used to manage Asynchronous tasks in the form of RecruiterTasks
type Recruiter interface {
	Start() error
}

// A RecruiterTask is a platform-specific task that can be performed by a Recruiter
// e.g. - LinkedIn Job aggregation
type RecruiterTask interface {
	Perform() error
}
