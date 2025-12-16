package persistence

type DocumentStorage interface {
	SaveDocument(docID string, content []byte) error
}

type Database interface {
	Connect() error
}
