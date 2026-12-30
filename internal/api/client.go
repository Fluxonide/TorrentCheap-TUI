package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Row struct {
	DownloadingStatus                                     string
	FullyDownloaded                                       *bool
	CreatedDateTime, ModifiedDateTime, CreatedDate        string
	Completed                                             bool            `json:"-"`
	TaskID                                                json.RawMessage `json:"taskId"`
	Name, UserFileHash, TaskName, TorrentName, TaskStatus string
	TaskType, DriveEmail, DriveStatus, InactivatedReason  string
	File                                                  bool
	SizeInBytes, TotalSizeBytes, DownloadSpeedBytes       int64
	SpeedBps, BytesConfirmed, BytesTotal                  int64
	FilesSaved, FilesTotal                                int
	Progress                                              float64
	TotalDoneBytes, ETASeconds                            int64
	Failed                                                bool
}
type result struct {
	Access, Refresh                                 string
	Files, ActiveTasks, FailedTasks, CompletedTasks []Row
	HasMoreCompleted                                bool
}
type params map[string]any

var client = &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

var ErrUnauthorized = errors.New("Sign in again • check email and password")

const host = "https://torrentcheap.com"

func request(token, path string, p params, out any) error {
	method := "POST"
	if p == nil {
		method = "GET"
	}
	return requestMethod(method, token, path, p, out)
}

func requestMethod(method, token, path string, p params, out any) error {
	var b []byte
	if p != nil {
		b, _ = json.Marshal(p)
	}
	req, err := http.NewRequest(method, host+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("Connection failed • check network and retry")
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return ErrUnauthorized
	}
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("Server returned HTTP %d", resp.StatusCode)
	}
	dec := json.NewDecoder(io.LimitReader(resp.Body, 32<<20))
	if p == nil && !strings.HasPrefix(path, "/api/") {
		return dec.Decode(out)
	}
	var env struct {
		Status            string
		Result            json.RawMessage
		AppsErrorMessages []struct{ ErrorMessage string }
	}
	if err = dec.Decode(&env); err != nil {
		return err
	}
	if len(env.AppsErrorMessages) > 0 {
		return errors.New(env.AppsErrorMessages[0].ErrorMessage)
	}
	if env.Status == "FAILED" || len(env.Result) == 0 {
		return errors.New("Request rejected")
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(env.Result, out)
}
