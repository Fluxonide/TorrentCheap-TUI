package api

import "errors"

type DriveConnection struct {
	ID          int64
	Email       string
	Status      string
	Destination string
}

type DriveConnections struct {
	Available   bool
	Connections []DriveConnection
}

type DrivePreview struct {
	Files     int
	Bytes     int64
	DriveFree int64
	SlotsUsed int
	SlotsMax  int
}

type DriveSaveResult struct {
	TaskID string
	Files  int
}

func DriveStatus(token string) (DriveConnections, error) {
	var res DriveConnections
	err := request(token, "/api/drive/connections", nil, &res)
	return res, err
}

func ActiveDrive(c DriveConnections) (DriveConnection, bool) {
	for _, conn := range c.Connections {
		if conn.Status == "ACTIVE" {
			return conn, true
		}
	}
	return DriveConnection{}, false
}

func PreviewDriveSave(token string, connectionID int64, fileID string) (DrivePreview, error) {
	return previewCloudSave(token, "/api/drive/saves/preview", connectionID, fileID)
}

func SaveToDrive(token string, connectionID int64, fileID string) (DriveSaveResult, error) {
	return saveToCloud(token, "/api/drive/saves", connectionID, fileID)
}

func previewCloudSave(token, path string, connectionID int64, fileID string) (DrivePreview, error) {
	if fileID == "" {
		return DrivePreview{}, errors.New("Missing file ID")
	}
	var preview DrivePreview
	err := request(token, path, params{
		"connectionId": connectionID,
		"fileIds":      []string{fileID},
	}, &preview)
	return preview, err
}

func saveToCloud(token, path string, connectionID int64, fileID string) (DriveSaveResult, error) {
	if fileID == "" {
		return DriveSaveResult{}, errors.New("Missing file ID")
	}
	var res DriveSaveResult
	err := request(token, path, params{
		"connectionId": connectionID,
		"fileIds":      []string{fileID},
	}, &res)
	return res, err
}
