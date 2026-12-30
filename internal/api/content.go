package api

func List(token string, tab int, id string) ([]Row, error) {
	var r result
	p := params{"page": 0, "rows": 100}
	path := "/api/tasks/get-my-tasks"
	if tab == 0 {
		path = "/api/content/list-my-files-at"
		p = params{}
		if id != "" {
			p["userFileHash"] = id
		}
	}
	if tab == 2 {
		path = "/api/tasks/get-task-history"
	}
	var rows []Row
	if tab == 2 {
		for page := 0; page < 50; page++ {
			var pageRes result
			if err := request(token, path, params{"page": page, "rows": 100}, &pageRes); err != nil {
				return nil, err
			}
			rows = append(rows, pageRes.CompletedTasks...)
			if !pageRes.HasMoreCompleted || len(pageRes.CompletedTasks) == 0 {
				break
			}
		}
	} else {
		if err := request(token, path, p, &r); err != nil {
			return nil, err
		}
		if tab == 0 {
			// Keep the list browsable on status lookup failure. Unknown folders cannot generate links.
			if err := folderStatus(token, r.Files); err == ErrUnauthorized {
				return nil, err
			}
			return r.Files, nil
		}
		rows = append(r.ActiveTasks, r.FailedTasks...)
	}
	for i, v := range rows {
		// Tasks report percentages, while file progress is a fraction.
		rows[i].Progress = v.Progress / 100
		rows[i].Completed = tab == 2
		rows[i].Failed = tab == 1 && i >= len(r.ActiveTasks)
		rows[i].Name = v.TaskName
		if v.TaskName == "" {
			rows[i].Name = v.TorrentName
		}
		rows[i].SizeInBytes = max(v.TotalSizeBytes, v.SizeInBytes, v.BytesTotal)
		if rows[i].DownloadSpeedBytes == 0 && v.SpeedBps > 0 {
			rows[i].DownloadSpeedBytes = v.SpeedBps
		}
		if rows[i].TotalDoneBytes == 0 && v.BytesConfirmed > 0 {
			rows[i].TotalDoneBytes = v.BytesConfirmed
		}
		if v.TaskType == "DRIVE_UPLOAD" && v.DriveStatus != "" {
			rows[i].TaskStatus = v.DriveStatus
		}
		if rows[i].CreatedDateTime == "" && v.CreatedDate != "" {
			rows[i].CreatedDateTime = v.CreatedDate
		}
		if rows[i].ETASeconds <= 0 && rows[i].DownloadSpeedBytes > 0 && rows[i].SizeInBytes > rows[i].TotalDoneBytes {
			rows[i].ETASeconds = (rows[i].SizeInBytes - rows[i].TotalDoneBytes) / rows[i].DownloadSpeedBytes
		}
	}
	return rows, nil
}

// MetaFile describes a single file entry inside a torrent's metadata.
type MetaFile struct {
	Path      string `json:"path"`
	SizeBytes int64  `json:"sizeBytes"`
}

// MetaDetails holds torrent metadata returned before starting a download task.
type MetaDetails struct {
	TorrentID       string     `json:"torrentId"`
	InfoHash        string     `json:"infoHash"`
	Name            string     `json:"name"`
	TotalSizeBytes  int64      `json:"totalSizeBytes"`
	CorrectedMagnet string     `json:"correctedMagnet"`
	Files           []MetaFile `json:"files"`
}

// GetMetaDetails fetches the file list and metadata for a magnet URI.
func GetMetaDetails(token, magnet string) (MetaDetails, error) {
	var d MetaDetails
	err := request(token, "/api/tasks/get-meta-details", params{"magnet": magnet}, &d)
	return d, err
}

func AddMagnet(token, uri string) error {
	return AddMagnetFiles(token, uri, nil)
}

// AddMagnetFiles queues a magnet download restricted to the given files (or all files when empty).
func AddMagnetFiles(token, uri string, files []MetaFile) error {
	if files == nil {
		files = []MetaFile{}
	}
	return request(token, "/api/tasks/accept-user-task", params{"magnetURL": uri, "files": files}, nil)
}
func DownloadLink(token string, f Row) (string, error) {
	if !f.Ready() {
		return "", ErrNotReady
	}
	path := "initiate-download"
	p := params{"selectedID": f.UserFileHash}
	if !f.File {
		path = "initiate-zip-download"
		p = params{"selectedIDs": []string{f.UserFileHash}}
	}
	var link string
	err := request(token, "/api/content/"+path, p, &link)
	return link, err
}
