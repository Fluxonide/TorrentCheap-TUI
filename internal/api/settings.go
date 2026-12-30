package api

// UserSettings holds user preferences returned by /api/user-settings/settings.
type UserSettings struct {
	SelectFilesWhenDownloading string `json:"selectFilesWhenDownloading"`
}

// PickFilesEnabled reports whether the account is configured to pick files before downloading.
func (s UserSettings) PickFilesEnabled() bool {
	return s.SelectFilesWhenDownloading == "Y"
}

// GetSettings fetches the authenticated user's settings.
func GetSettings(token string) (UserSettings, error) {
	var s UserSettings
	err := request(token, "/api/user-settings/settings", nil, &s)
	return s, err
}

// SetPickFilesBeforeDownloading updates the selectFilesWhenDownloading user setting.
func SetPickFilesBeforeDownloading(token string, enabled bool) (UserSettings, error) {
	val := "N"
	if enabled {
		val = "Y"
	}
	var s UserSettings
	err := requestMethod("PUT", token, "/api/user-settings/settings", params{"selectFilesWhenDownloading": val}, &s)
	return s, err
}
