package api

import "errors"

type Storage struct {
	MaxTaskSlots, UsedTaskSlots, MaxTaskTryTimeMins int
	MaxDriveUploadSlots, UsedDriveUploadSlots       int
	UsedSpaceBytes                                  int64
	MaxSpaceBytes                                   int64
}

type LinkAllowance struct {
	Allowed        bool
	MaxBytes       int64
	UsedBytes      int64
	ReservedBytes  int64
	RemainingBytes int64
	ResetAt        string
	IsDefault      bool
}

func StorageUsage(token string) (Storage, error) {
	var response struct{ Result Storage }
	err := request(token, "/api/user-settings/limits", nil, &response)
	if err == nil && response.Result.MaxSpaceBytes <= 0 {
		err = errors.New("Storage limit unavailable")
	}
	return response.Result, err
}

func DirectLinkAllowance(token string) (LinkAllowance, error) {
	var response struct{ Result LinkAllowance }
	err := request(token, "/api/user-settings/link-allowance", nil, &response)
	return response.Result, err
}
