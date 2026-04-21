package sync

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"gdrive-sync/internal/config"
	"gdrive-sync/internal/drive"
	"gdrive-sync/internal/local"
)

type Operation string

const (
	OpUpload      Operation = "upload"
	OpDownload   Operation = "download"
	OpDelete     Operation = "delete"
	OpDeleteLocal Operation = "delete_local"
	OpUpdate     Operation = "update"
	OpSkip       Operation = "skip"
)

type SyncAction struct {
	Operation Operation
	Path      string
	LocalPath string
	DriveID   string
	MD5       string
}

type Syncer struct {
	driveClient   *drive.Client
	localScanner  *local.Scanner
	statePath     string
	state         *config.State
	conflictRes   string
	direction     string
	logger        *log.Logger
}

func New(driveClient *drive.Client, localScanner *local.Scanner, statePath, conflictRes, direction string, logger *log.Logger) *Syncer {
	return &Syncer{
		driveClient:   driveClient,
		localScanner:  localScanner,
		statePath:    statePath,
		state:        &config.State{DriveFiles: make(map[string]config.FileState)},
		conflictRes:  conflictRes,
		direction:   direction,
		logger:       logger,
	}
}

func (s *Syncer) LoadState() error {
	state, err := config.LoadState(s.statePath)
	if err != nil {
		return err
	}
	s.state = state
	return nil
}

func (s *Syncer) SaveState() error {
	return config.SaveState(s.statePath, s.state)
}

func (s *Syncer) Sync(ctx context.Context) ([]SyncAction, error) {
	s.logger.Println("Scanning local files...")
	localFiles, err := s.localScanner.Scan()
	if err != nil {
		return nil, fmt.Errorf("failed to scan local files: %w", err)
	}
	s.logger.Printf("Found %d local files", len(localFiles))

	s.logger.Println("Fetching Drive files...")
	driveFiles, err := s.driveClient.ListAllFiles(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Drive files: %w", err)
	}
	s.logger.Printf("Found %d Drive files", len(driveFiles))

	actions := s.detectDeletions(localFiles, driveFiles)
	actions = append(actions, s.calculateActions(localFiles, driveFiles)...)

	var pendingCount int
	for _, action := range actions {
		if action.Operation != OpSkip {
			pendingCount++
		}
	}

	if pendingCount > 0 {
		s.logger.Printf("Planned actions: %d", pendingCount)
		for _, action := range actions {
			if action.Operation != OpSkip {
				s.logger.Printf("  %s: %s", action.Operation, action.Path)
			}
		}
	}

	if err := s.executeActions(ctx, actions); err != nil {
		return nil, err
	}

	return actions, nil
}

func (s *Syncer) detectDeletions(localFiles map[string]*local.FileInfo, driveFiles map[string]*drive.FileInfo) []SyncAction {
	var actions []SyncAction

	if s.direction == "both" || s.direction == "local_to_remote" {
		for path := range s.state.LocalFiles {
			if _, exists := localFiles[path]; !exists {
				driveFile, driveExists := driveFiles[path]
				if driveExists {
					actions = append(actions, SyncAction{
						Operation: OpDelete,
						Path:       path,
						DriveID:    driveFile.ID,
					})
				}
			}
		}
	}

	if s.direction == "both" || s.direction == "remote_to_local" {
		for path := range s.state.DriveFiles {
			if _, exists := driveFiles[path]; !exists {
				localExists := localFiles[path]
				if localExists != nil {
					actions = append(actions, SyncAction{
						Operation: OpDeleteLocal,
						Path:       path,
						LocalPath:  filepath.Join(s.localScanner.RootPath, path),
					})
				}
			}
		}
	}

	return actions
}

func (s *Syncer) calculateActions(localFiles map[string]*local.FileInfo, driveFiles map[string]*drive.FileInfo) []SyncAction {
	var actions []SyncAction

	for path, localFile := range localFiles {
		driveFile, exists := driveFiles[path]

		if !exists {
			if s.direction == "both" || s.direction == "local_to_remote" {
				actions = append(actions, SyncAction{
					Operation: OpUpload,
					Path:       path,
					LocalPath:  filepath.Join(s.localScanner.RootPath, path),
					MD5:        localFile.MD5,
					DriveID:    "",
				})
			}
			continue
		}

		if localFile.MD5 != driveFile.MD5 {
			localNewer := localFile.ModifiedTime.After(driveFile.ModifiedTime)

			switch s.conflictRes {
			case "local":
				if s.direction == "both" || s.direction == "local_to_remote" {
					actions = append(actions, SyncAction{
						Operation: OpUpload,
						Path:       path,
						LocalPath:  filepath.Join(s.localScanner.RootPath, path),
						DriveID:    driveFile.ID,
						MD5:        localFile.MD5,
					})
				}
			case "remote":
				if s.direction == "both" || s.direction == "remote_to_local" {
					actions = append(actions, SyncAction{
						Operation: OpDownload,
						Path:       path,
						LocalPath:  filepath.Join(s.localScanner.RootPath, path),
						DriveID:    driveFile.ID,
						MD5:        driveFile.MD5,
					})
				}
			case "newest":
				if s.direction == "both" || s.direction == "local_to_remote" {
					if localNewer {
						actions = append(actions, SyncAction{
							Operation: OpUpload,
							Path:       path,
							LocalPath:  filepath.Join(s.localScanner.RootPath, path),
							DriveID:    driveFile.ID,
							MD5:        localFile.MD5,
						})
					}
				}
				if s.direction == "both" || s.direction == "remote_to_local" {
					if !localNewer {
						actions = append(actions, SyncAction{
							Operation: OpDownload,
							Path:       path,
							LocalPath:  filepath.Join(s.localScanner.RootPath, path),
							DriveID:    driveFile.ID,
							MD5:        driveFile.MD5,
						})
					}
				}
			default:
				actions = append(actions, SyncAction{
					Operation: OpSkip,
					Path:       path,
				})
			}
		} else {
			actions = append(actions, SyncAction{
				Operation: OpSkip,
				Path:       path,
			})
		}
	}

	if s.direction == "both" || s.direction == "remote_to_local" {
		for path, driveFile := range driveFiles {
			if _, exists := localFiles[path]; !exists {
				actions = append(actions, SyncAction{
					Operation: OpDownload,
					Path:       path,
					LocalPath:  filepath.Join(s.localScanner.RootPath, path),
					DriveID:    driveFile.ID,
					MD5:        driveFile.MD5,
				})
			}
		}
	}

	return actions
}

func (s *Syncer) executeActions(ctx context.Context, actions []SyncAction) error {
	dirActions := []SyncAction{}
	fileActions := []SyncAction{}

	for _, action := range actions {
		if action.Operation == OpSkip {
			continue
		}

		dir := filepath.Dir(action.Path)
		isDir := dir != "." && dir != ""

		if isDir {
			dirActions = append(dirActions, action)
		} else {
			fileActions = append(fileActions, action)
		}
	}

	for _, action := range fileActions {
		switch action.Operation {
		case OpUpload:
			if action.DriveID != "" {
				if err := s.updateFile(ctx, action); err != nil {
					s.logger.Printf("ERROR updating %s: %v", action.Path, err)
					continue
				}
				s.logger.Printf("Updated: %s", action.Path)
			} else {
				if err := s.uploadFile(ctx, action); err != nil {
					s.logger.Printf("ERROR uploading %s: %v", action.Path, err)
					continue
				}
				s.logger.Printf("Uploaded: %s", action.Path)
			}

		case OpDownload:
			if err := s.downloadFile(ctx, action); err != nil {
				s.logger.Printf("ERROR downloading %s: %v", action.Path, err)
				continue
			}
			s.logger.Printf("Downloaded: %s", action.Path)

		case OpDelete:
			if err := s.driveClient.DeleteFile(ctx, action.DriveID); err != nil {
				s.logger.Printf("ERROR deleting from Drive %s: %v", action.Path, err)
				continue
			}
			s.logger.Printf("Deleted from Drive: %s", action.Path)
			delete(s.state.DriveFiles, action.Path)

		case OpDeleteLocal:
			if err := os.Remove(action.LocalPath); err != nil {
				s.logger.Printf("ERROR deleting local file %s: %v", action.Path, err)
				continue
			}
			s.logger.Printf("Deleted local file: %s", action.Path)
			delete(s.state.LocalFiles, action.Path)

		case OpUpdate:
			if err := s.updateFile(ctx, action); err != nil {
				s.logger.Printf("ERROR updating %s: %v", action.Path, err)
				continue
			}
			s.logger.Printf("Updated: %s", action.Path)
		}

		s.state.DriveFiles[action.Path] = config.FileState{
			ID:           action.DriveID,
			Name:         filepath.Base(action.Path),
			MD5:          action.MD5,
			ModifiedTime: time.Now().Unix(),
		}
	}

	for path, localFile := range s.localScanner.LastScan {
		s.state.LocalFiles[path] = config.FileState{
			ID:           "",
			Name:         filepath.Base(path),
			MD5:          localFile.MD5,
			ModifiedTime: localFile.ModifiedTime.Unix(),
		}
	}

	return s.SaveState()
}

func (s *Syncer) uploadFile(ctx context.Context, action SyncAction) error {
	absLocalPath := filepath.Join(s.localScanner.RootPath, action.Path)

	dir := filepath.Dir(absLocalPath)
	if err := s.localScanner.CreateDirectory(dir); err != nil {
		return err
	}

	fileID, err := s.driveClient.UploadFile(ctx, absLocalPath, action.Path)
	if err != nil {
		return err
	}

	action.DriveID = fileID
	return nil
}

func (s *Syncer) downloadFile(ctx context.Context, action SyncAction) error {
	absLocalPath := filepath.Join(s.localScanner.RootPath, action.Path)

	dir := filepath.Dir(absLocalPath)
	if err := s.localScanner.CreateDirectory(dir); err != nil {
		return err
	}

	return s.driveClient.DownloadFile(ctx, action.DriveID, absLocalPath)
}

func (s *Syncer) updateFile(ctx context.Context, action SyncAction) error {
	absLocalPath := filepath.Join(s.localScanner.RootPath, action.Path)
	return s.driveClient.UpdateFile(ctx, action.DriveID, absLocalPath)
}

func (s *Syncer) ensureLocalDirectory(localPath string) error {
	dir := filepath.Dir(localPath)
	if dir == "." || dir == "" {
		return nil
	}
	return s.localScanner.CreateDirectory(filepath.Join(s.localScanner.RootPath, dir))
}