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
	var response struct{ Result DriveConnections }
	err := request(token, "/api/drive/connections", nil, &response)
	return response.Result, err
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
	if fileID == "" {
		return DrivePreview{}, errors.New("Missing file ID")
	}
	var preview DrivePreview
	err := request(token, "/api/drive/saves/preview", params{
		"connectionId": connectionID,
		"fileIds":      []string{fileID},
	}, &preview)
	return preview, err
}

func SaveToDrive(token string, connectionID int64, fileID string) (DriveSaveResult, error) {
	if fileID == "" {
		return DriveSaveResult{}, errors.New("Missing file ID")
	}
	var res DriveSaveResult
	err := request(token, "/api/drive/saves", params{
		"connectionId": connectionID,
		"fileIds":      []string{fileID},
	}, &res)
	return res, err
}
