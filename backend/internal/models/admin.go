package models

import "time"

// PopularTemplate is a template row ranked by how often it has been used.
type PopularTemplate struct {
	ID        uint64 `json:"id"`
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	Mode      string `json:"mode"`
	Category  string `json:"category"`
	Uses      int    `json:"uses"`
	Published bool   `json:"published"`
}

// AdminSession is one stored photo session as the admin gallery shows it.
type AdminSession struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Mode       string    `json:"mode"`
	Title      string    `json:"title"`
	Status     string    `json:"status"`
	PhotoCount int       `json:"photoCount"`
	PhotoBytes int64     `json:"photoBytes"`
	HasExport  bool      `json:"hasExport"`
	LiveShares int       `json:"liveShares"`
	RoomCode   string    `json:"roomCode"`
	CreatedAt  time.Time `json:"createdAt"`
	ExpiresAt  time.Time `json:"expiresAt"`
	Expired    bool      `json:"expired"`
}

// AdminRoomRecord is a room row kept in the database. Display names are never stored.
type AdminRoomRecord struct {
	Code             string    `json:"code"`
	Status           string    `json:"status"`
	Capacity         int       `json:"capacity"`
	PhotosPerPerson  int       `json:"photosPerPerson"`
	CountdownSeconds int       `json:"countdownSeconds"`
	Locked           bool      `json:"locked"`
	SessionID        string    `json:"sessionId"`
	Submissions      int       `json:"submissions"`
	Live             bool      `json:"live"`
	CreatedAt        time.Time `json:"createdAt"`
	LastActivityAt   time.Time `json:"lastActivityAt"`
	ExpiresAt        time.Time `json:"expiresAt"`
}

// AdminOverview is everything the dashboard shows.
type AdminOverview struct {
	ActiveSessions     int64             `json:"activeSessions"`
	TotalSessions      int64             `json:"totalSessions"`
	ActiveRooms        int64             `json:"activeRooms"`
	TotalRooms         int64             `json:"totalRooms"`
	TotalAssets        int64             `json:"totalAssets"`
	PublishedTemplates int64             `json:"publishedTemplates"`
	UserStorageBytes   int64             `json:"userStorageBytes"`
	AssetStorageBytes  int64             `json:"assetStorageBytes"`
	ExpiredSessions    int64             `json:"expiredSessions"`
	RecentSessions     []AdminSession    `json:"recentSessions"`
	PopularTemplates   []PopularTemplate `json:"popularTemplates"`
	MaintenanceMode    bool              `json:"maintenanceMode"`
	CleanupLastRun     *time.Time        `json:"cleanupLastRun"`
}

// AdminSettings is the full editable configuration. Secrets never appear here.
type AdminSettings struct {
	AppName                string   `json:"appName"`
	Tagline                string   `json:"tagline"`
	PhotoRetentionHours    int      `json:"photoRetentionHours"`
	ShareRetentionDays     int      `json:"shareRetentionDays"`
	RoomExpirationMinutes  int      `json:"roomExpirationMinutes"`
	MaxRoomCapacity        int      `json:"maxRoomCapacity"`
	MaxUploadBytes         int64    `json:"maxUploadBytes"`
	AllowedImageFormats    []string `json:"allowedImageFormats"`
	DefaultShareVisibility string   `json:"defaultShareVisibility"`
	MaintenanceMode        bool     `json:"maintenanceMode"`
	CleanupIntervalMinutes int      `json:"cleanupIntervalMinutes"`
}

// AdminSettingsInput carries only the fields the dashboard sent.
type AdminSettingsInput struct {
	AppName                *string   `json:"appName"`
	Tagline                *string   `json:"tagline"`
	PhotoRetentionHours    *int      `json:"photoRetentionHours"`
	ShareRetentionDays     *int      `json:"shareRetentionDays"`
	RoomExpirationMinutes  *int      `json:"roomExpirationMinutes"`
	MaxRoomCapacity        *int      `json:"maxRoomCapacity"`
	MaxUploadBytes         *int64    `json:"maxUploadBytes"`
	AllowedImageFormats    *[]string `json:"allowedImageFormats"`
	DefaultShareVisibility *string   `json:"defaultShareVisibility"`
	MaintenanceMode        *bool     `json:"maintenanceMode"`
}

// CleanupReport is what one retention pass removed.
type CleanupReport struct {
	StartedAt  time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt"`
	Sessions   int       `json:"sessions"`
	Files      int       `json:"files"`
	Rooms      int       `json:"rooms"`
	Shares     int       `json:"shares"`
	Errors     int       `json:"errors"`
}

// CleanupStatus tells the admin what the next pass would remove.
type CleanupStatus struct {
	LastRun            *time.Time     `json:"lastRun"`
	LastReport         *CleanupReport `json:"lastReport"`
	PendingSessions    int            `json:"pendingSessions"`
	PendingRooms       int            `json:"pendingRooms"`
	PendingShares      int            `json:"pendingShares"`
	IntervalMinutes    int            `json:"intervalMinutes"`
	RetentionHours     int            `json:"retentionHours"`
	ShareRetentionDays int            `json:"shareRetentionDays"`
}

// StorageUsage is a filesystem count of stored user content and admin assets.
type StorageUsage struct {
	PhotoFiles       int   `json:"photoFiles"`
	PhotoBytes       int64 `json:"photoBytes"`
	CompositionFiles int   `json:"compositionFiles"`
	CompositionBytes int64 `json:"compositionBytes"`
	AssetFiles       int   `json:"assetFiles"`
	AssetBytes       int64 `json:"assetBytes"`
}
