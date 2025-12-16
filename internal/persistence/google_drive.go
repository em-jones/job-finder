package persistence

type GoogleDriveConfig struct {
}
type GoogleDrivetorage struct {
}

func NewGoogleDriveStorage(config GoogleDriveConfig) (*GoogleDrivetorage, error) {
	return &GoogleDrivetorage{}, nil
}

func (g *GoogleDrivetorage) SaveDocument(docID string, content []byte) error {
	return nil
}
