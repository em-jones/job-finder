package tasks

import (
	"github.com/em-jones/job-finder/v2/internal/persistence"
	"github.com/em-jones/job-finder/v2/internal/recruiter"
)

type CoverLetterCreator interface {
	WriteCoverLetter(job *recruiter.Job) (string, error)
}

type LinkedInCoverLetterWriter struct {
	Storage            *persistence.DocumentStorage
	CoverLetterDrafter *recruiter.CoverLetterDrafter
}

func NewLinkedInCoverLetterWriter(storage *persistence.DocumentStorage, drafter *recruiter.CoverLetterDrafter) *LinkedInCoverLetterWriter {
	return &LinkedInCoverLetterWriter{
		Storage:            storage,
		CoverLetterDrafter: drafter,
	}
}

func AddOne(b int) int {
	return b + 1
}
