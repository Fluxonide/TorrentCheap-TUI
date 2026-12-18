package api

import "errors"

var ErrNotReady = errors.New("Download not ready yet")

// The list endpoint may report ACTIVE and 1.0 for an incomplete folder.
// Only the folder status endpoint verifies all of its contents.
func (r Row) Ready() bool {
	if !r.File {
		return r.FullyDownloaded != nil && *r.FullyDownloaded
	}
	return r.DownloadingStatus == "ACTIVE" && r.Progress >= 1
}

func (r Row) Unknown() bool {
	if !r.File {
		return r.FullyDownloaded == nil
	}
	return r.DownloadingStatus == ""
}

func folderStatus(token string, rows []Row) error {
	var ids []string
	for _, r := range rows {
		if !r.File && !r.Ready() {
			ids = append(ids, r.UserFileHash)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	var status []Row
	err := request(token, "/api/content/get-my-folders-download-status", params{"folderUserFileHashes": ids}, &status)
	if err != nil {
		return err
	}
	byID := make(map[string]*bool, len(status))
	for _, r := range status {
		byID[r.UserFileHash] = r.FullyDownloaded
	}
	for i, r := range rows {
		if !r.File && !r.Ready() {
			rows[i].FullyDownloaded = byID[r.UserFileHash]
		}
	}
	return nil
}

// Refresh only items that are waiting on the server.
func RefreshProgress(token string, rows []Row) error {
	if err := folderStatus(token, rows); err != nil {
		return err
	}
	var ids []string
	for _, r := range rows {
		if r.File && !r.Ready() {
			ids = append(ids, r.UserFileHash)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	var updates []Row
	if err := request(token, "/api/content/get-my-files-progress", params{"userFileHashes": ids}, &updates); err != nil {
		return err
	}
	byID := make(map[string]Row, len(updates))
	for _, r := range updates {
		byID[r.UserFileHash] = r
	}
	for i, r := range rows {
		if v, ok := byID[r.UserFileHash]; ok && r.File {
			rows[i].Progress = v.Progress
			if v.DownloadingStatus != "" {
				rows[i].DownloadingStatus = v.DownloadingStatus
			}
		}
	}
	return nil
}
