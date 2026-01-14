package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Status represents the current state of a download
type Status int

const (
	StatusPending Status = iota
	StatusDownloading
	StatusCompleted
	StatusError
	StatusCancelled
)

func (s Status) String() string {
	switch s {
	case StatusPending:
		return "Pending"
	case StatusDownloading:
		return "Downloading"
	case StatusCompleted:
		return "Completed"
	case StatusError:
		return "Error"
	case StatusCancelled:
		return "Cancelled"
	default:
		return "Unknown"
	}
}

// Download represents a single download task
type Download struct {
	ID         int
	URL        string
	Filename   string
	FilePath   string
	Status     Status
	Progress   float64
	TotalSize  int64
	Downloaded int64
	Speed      float64 // bytes per second
	Error      error
	cancel     context.CancelFunc
	ctx        context.Context
}

// ProgressMsg is sent when download progress updates
type ProgressMsg struct {
	ID         int
	Progress   float64
	Downloaded int64
	TotalSize  int64
	Speed      float64
}

// CompleteMsg is sent when download completes
type CompleteMsg struct {
	ID    int
	Error error
}

// Manager handles multiple concurrent downloads
type Manager struct {
	downloads     map[int]*Download
	nextID        int
	folder        string
	mu            sync.RWMutex
	maxConcurrent int
	client        *http.Client
}

// NewManager creates a new download manager
func NewManager(folder string) *Manager {
	return &Manager{
		downloads:     make(map[int]*Download),
		nextID:        1,
		folder:        folder,
		maxConcurrent: 5,
		client: &http.Client{
			Timeout: 0, // No timeout for large files
		},
	}
}

// SetFolder updates the download folder
func (m *Manager) SetFolder(folder string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.folder = folder
}

// GetFolder returns the current download folder
func (m *Manager) GetFolder() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.folder
}

// AddDownload adds a new download and returns its ID
func (m *Manager) AddDownload(url string) *Download {
	m.mu.Lock()
	defer m.mu.Unlock()

	filename := extractFilename(url)
	ctx, cancel := context.WithCancel(context.Background())

	download := &Download{
		ID:       m.nextID,
		URL:      url,
		Filename: filename,
		FilePath: filepath.Join(m.folder, filename),
		Status:   StatusPending,
		ctx:      ctx,
		cancel:   cancel,
	}

	m.downloads[m.nextID] = download
	m.nextID++

	return download
}

// GetDownload returns a download by ID
func (m *Manager) GetDownload(id int) *Download {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.downloads[id]
}

// GetAllDownloads returns all downloads
func (m *Manager) GetAllDownloads() []*Download {
	m.mu.RLock()
	defer m.mu.RUnlock()

	downloads := make([]*Download, 0, len(m.downloads))
	for _, d := range m.downloads {
		downloads = append(downloads, d)
	}
	return downloads
}

// StartDownload begins downloading in the background
func (m *Manager) StartDownload(id int, progressChan chan<- ProgressMsg, completeChan chan<- CompleteMsg) {
	m.mu.RLock()
	download := m.downloads[id]
	m.mu.RUnlock()

	if download == nil {
		return
	}

	go m.doDownload(download, progressChan, completeChan)
}

func (m *Manager) doDownload(d *Download, progressChan chan<- ProgressMsg, completeChan chan<- CompleteMsg) {
	d.Status = StatusDownloading

	// Create HTTP request with context
	req, err := http.NewRequestWithContext(d.ctx, "GET", d.URL, nil)
	if err != nil {
		d.Status = StatusError
		d.Error = err
		completeChan <- CompleteMsg{ID: d.ID, Error: err}
		return
	}

	// Set headers
	req.Header.Set("User-Agent", "GoDown/1.0")

	resp, err := m.client.Do(req)
	if err != nil {
		d.Status = StatusError
		d.Error = err
		completeChan <- CompleteMsg{ID: d.ID, Error: err}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		d.Status = StatusError
		d.Error = fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		completeChan <- CompleteMsg{ID: d.ID, Error: d.Error}
		return
	}

	d.TotalSize = resp.ContentLength

	// Create the file
	out, err := os.Create(d.FilePath)
	if err != nil {
		d.Status = StatusError
		d.Error = err
		completeChan <- CompleteMsg{ID: d.ID, Error: err}
		return
	}
	defer out.Close()

	// Download with progress tracking
	buf := make([]byte, 32*1024) // 32KB buffer
	startTime := time.Now()
	lastUpdate := startTime

	for {
		select {
		case <-d.ctx.Done():
			d.Status = StatusCancelled
			completeChan <- CompleteMsg{ID: d.ID, Error: context.Canceled}
			return
		default:
		}

		n, err := resp.Body.Read(buf)
		if n > 0 {
			_, writeErr := out.Write(buf[:n])
			if writeErr != nil {
				d.Status = StatusError
				d.Error = writeErr
				completeChan <- CompleteMsg{ID: d.ID, Error: writeErr}
				return
			}

			d.Downloaded += int64(n)

			// Calculate progress and speed
			if d.TotalSize > 0 {
				d.Progress = float64(d.Downloaded) / float64(d.TotalSize)
			}

			elapsed := time.Since(startTime).Seconds()
			if elapsed > 0 {
				d.Speed = float64(d.Downloaded) / elapsed
			}

			// Send progress update (throttled)
			if time.Since(lastUpdate) >= 100*time.Millisecond {
				progressChan <- ProgressMsg{
					ID:         d.ID,
					Progress:   d.Progress,
					Downloaded: d.Downloaded,
					TotalSize:  d.TotalSize,
					Speed:      d.Speed,
				}
				lastUpdate = time.Now()
			}
		}

		if err == io.EOF {
			break
		}
		if err != nil {
			d.Status = StatusError
			d.Error = err
			completeChan <- CompleteMsg{ID: d.ID, Error: err}
			return
		}
	}

	d.Status = StatusCompleted
	d.Progress = 1.0
	completeChan <- CompleteMsg{ID: d.ID, Error: nil}
}

// CancelDownload cancels a download
func (m *Manager) CancelDownload(id int) {
	m.mu.RLock()
	download := m.downloads[id]
	m.mu.RUnlock()

	if download != nil && download.cancel != nil {
		download.cancel()
	}
}

// RemoveDownload removes a download from the list
func (m *Manager) RemoveDownload(id int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if d, exists := m.downloads[id]; exists {
		if d.cancel != nil {
			d.cancel()
		}
		delete(m.downloads, id)
	}
}

// extractFilename extracts filename from URL
func extractFilename(url string) string {
	// Get the last part of the URL path
	for i := len(url) - 1; i >= 0; i-- {
		if url[i] == '/' {
			name := url[i+1:]
			// Remove query parameters
			for j := 0; j < len(name); j++ {
				if name[j] == '?' {
					name = name[:j]
					break
				}
			}
			if name != "" {
				return name
			}
			break
		}
	}
	return fmt.Sprintf("download_%d", time.Now().Unix())
}

// FormatSize formats bytes to human readable format
func FormatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// FormatSpeed formats speed to human readable format
func FormatSpeed(bytesPerSec float64) string {
	return FormatSize(int64(bytesPerSec)) + "/s"
}
