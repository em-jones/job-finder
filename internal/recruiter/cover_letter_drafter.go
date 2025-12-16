package recruiter

type CoverLetterDrafter interface {
	DraftCoverLetter(job *Job) (string, error)
}

type ClaudeCoverLetterDrafter struct {
}

func NewClaudeCoverLetterDrafter() *ClaudeCoverLetterDrafter {
	return &ClaudeCoverLetterDrafter{}
}

func (c *ClaudeCoverLetterDrafter) DraftCoverLetter(job *Job) (string, error) {
	return "This is a drafted cover letter for the job: ", nil
}
