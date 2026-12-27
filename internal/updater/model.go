package updater

type ReleaseAsset struct {
	Name        string `json:"name"`
	DownloadURL string `json:"browser_download_url"`
	Size        int64  `json:"size"`
}

type UpdateStatus struct {
	CurrentVersion  string `json:"current_version"`
	LatestVersion   string `json:"latest_version,omitempty"`
	UpdateAvailable bool   `json:"update_available"`
	Offline         bool   `json:"offline"`
	ReleaseName     string `json:"release_name,omitempty"`
	ReleaseNotes    string `json:"release_notes,omitempty"`
	ReleaseURL      string `json:"release_url,omitempty"`
	PublishedAt     string `json:"published_at,omitempty"`
	AssetName       string `json:"asset_name,omitempty"`
	AssetURL        string `json:"asset_url,omitempty"`
	AssetSize       int64  `json:"asset_size,omitempty"`
	HasChecksum     bool   `json:"has_checksum"`
	CheckedAt       string `json:"checked_at"`
	Message         string `json:"message,omitempty"`
}

type ApplyResult struct {
	DownloadedPath   string `json:"downloaded_path"`
	ChecksumVerified bool   `json:"checksum_verified"`
	Launched         bool   `json:"launched"`
	ShouldQuit       bool   `json:"should_quit"`
	Message          string `json:"message"`
}
