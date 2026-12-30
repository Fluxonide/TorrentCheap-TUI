package api

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

// IsMagnet reports whether source looks like a magnet URI with an info-hash urn.
func IsMagnet(source string) bool {
	lower := strings.ToLower(source)
	return strings.HasPrefix(lower, "magnet:?") && strings.Contains(lower, "xt=urn:")
}

func AddSource(token, source string) error {
	if IsMagnet(source) {
		return AddMagnet(token, source)
	}
	u, err := url.Parse(source)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return errors.New("Enter a magnet or HTTP(S) link")
	}
	return request(token, "/api/tasks/accept-user-task", params{"link": source}, nil)
}

func Rename(token, id, name string) error {
	return request(token, "/api/content/rename-user-file", params{"userFileHash": id, "newName": name}, nil)
}

func NewFolder(token, parent, name string) error {
	p := params{"name": name, "parentUserFileHash": nil}
	if parent != "" {
		p["parentUserFileHash"] = parent
	}
	return request(token, "/api/content/create-folder", p, nil)
}

func DeleteFile(token, id string) error {
	if id == "" {
		return errors.New("Missing file ID")
	}
	return request(token, "/api/content/delete-user-files", params{"userFileHashes": []string{id}}, nil)
}

func RemoveTask(token string, id json.RawMessage, history bool) error {
	if len(id) == 0 || string(id) == "null" {
		return errors.New("Missing task ID")
	}
	if history {
		return request(token, "/api/tasks/delete-task-history", params{"taskIds": []json.RawMessage{id}}, nil)
	}
	return request(token, "/api/tasks/stop-task", params{"taskId": id}, nil)
}
