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

func AddMagnet(token, uri string) error {
	return request(token, "/api/tasks/accept-user-task", params{"magnetURL": uri, "files": []string{}}, nil)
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
