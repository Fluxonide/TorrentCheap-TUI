package api

// S3Storage describes a configured S3-compatible storage destination.
type S3Storage struct {
	ID          int64
	Name        string
	Bucket      string
	Region      string
	Endpoint    string
	Prefix      string
	Status      string
	Destination string
}

// Label returns a human-readable identifier for the S3 destination.
func (s S3Storage) Label() string {
	switch {
	case s.Name != "" && s.Bucket != "":
		return s.Name + " (" + s.Bucket + ")"
	case s.Name != "":
		return s.Name
	case s.Bucket != "":
		return s.Bucket
	case s.Destination != "":
		return s.Destination
	default:
		return "S3 storage"
	}
}

// S3Connections holds the user's S3 storage availability and configured targets.
type S3Connections struct {
	Available bool
	Storages  []S3Storage
}

// OneDriveConnection describes a linked OneDrive account.
type OneDriveConnection struct {
	ID          int64
	Email       string
	Status      string
	Destination string
}

// OneDriveConnections holds the user's OneDrive availability and linked accounts.
type OneDriveConnections struct {
	Available   bool
	Connections []OneDriveConnection
}

// S3Status fetches the authenticated user's S3 storage connections.
func S3Status(token string) (S3Connections, error) {
	var res S3Connections
	err := request(token, "/api/s3/connections", nil, &res)
	return res, err
}

// ActiveS3 returns the first active S3 storage target, if any.
func ActiveS3(c S3Connections) (S3Storage, bool) {
	for _, s := range c.Storages {
		if s.Status == "ACTIVE" || (s.Status == "" && s.ID > 0) {
			return s, true
		}
	}
	return S3Storage{}, false
}

// PreviewS3Save previews saving a file or folder to S3 storage.
func PreviewS3Save(token string, connectionID int64, fileID string) (DrivePreview, error) {
	return previewCloudSave(token, "/api/s3/saves/preview", connectionID, fileID)
}

// SaveToS3 starts saving a file or folder to S3 storage.
func SaveToS3(token string, connectionID int64, fileID string) (DriveSaveResult, error) {
	return saveToCloud(token, "/api/s3/saves", connectionID, fileID)
}

// OneDriveStatus fetches the authenticated user's OneDrive connections.
func OneDriveStatus(token string) (OneDriveConnections, error) {
	var res OneDriveConnections
	err := request(token, "/api/onedrive/connections", nil, &res)
	return res, err
}

// ActiveOneDrive returns the first active OneDrive connection, if any.
func ActiveOneDrive(c OneDriveConnections) (OneDriveConnection, bool) {
	for _, conn := range c.Connections {
		if conn.Status == "ACTIVE" {
			return conn, true
		}
	}
	return OneDriveConnection{}, false
}
