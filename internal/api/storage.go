package api

import "errors"

type Storage struct {
	MaxTaskSlots, UsedTaskSlots, MaxTaskTryTimeMins int
	PrivateTorrentsAllowed                          string
	UsedSpaceBytes                                  int64
	MaxSpaceBytes                                   int64
}

func StorageUsage(token string) (Storage, error) {
	var response struct{ Result Storage }
	err := request(token, "/api/user-settings/limits", nil, &response)
	if err == nil && response.Result.MaxSpaceBytes <= 0 {
		err = errors.New("Storage limit unavailable")
	}
	return response.Result, err
}
