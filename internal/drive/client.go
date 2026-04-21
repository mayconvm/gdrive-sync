package drive

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/api/drive/v3"
)

type FileInfo struct {
	ID           string
	Name         string
	Path         string
	MD5          string
	Size         int64
	ModifiedTime time.Time
	MimeType     string
	IsFolder     bool
	ParentID     string
}

type Client struct {
	service     *drive.Service
	rootFolder string
	folderMap  map[string]string
}

func New(service *drive.Service, rootFolder string) *Client {
	return &Client{
		service:     service,
		rootFolder:  rootFolder,
		folderMap:   make(map[string]string),
	}
}

func (c *Client) FindOrCreateFolder(ctx context.Context, name, parentID string) (string, error) {
	if parentID == "" {
		parentID = "root"
	}

	query := fmt.Sprintf("name='%s' and mimeType='application/vnd.google-apps.folder' and '%s' in parents and trashed=false", name, parentID)
	r, err := c.service.Files.List().Q(query).Spaces("drive").Do()
	if err != nil {
		return "", fmt.Errorf("failed to search folder: %w", err)
	}

	if len(r.Files) > 0 {
		return r.Files[0].Id, nil
	}

	return c.CreateFolder(ctx, name, parentID)
}

func (c *Client) CreateFolder(ctx context.Context, name, parentID string) (string, error) {
	if parentID == "" {
		parentID = "root"
	}

	f := &drive.File{
		Name:     name,
		MimeType: "application/vnd.google-apps.folder",
		Parents: []string{parentID},
	}

	file, err := c.service.Files.Create(f).Do()
	if err != nil {
		return "", fmt.Errorf("failed to create folder: %w", err)
	}

	return file.Id, nil
}

func (c *Client) ListAllFiles(ctx context.Context) (map[string]*FileInfo, error) {
	files := make(map[string]*FileInfo)

	if err := c.buildFolderMap(ctx); err != nil {
		return nil, err
	}

	pageToken := ""
	for {
		r, err := c.service.Files.List().
			Q("trashed=false").
			Spaces("drive").
			PageSize(1000).
			Fields("nextPageToken, files(id, name, mimeType, md5Checksum, size, modifiedTime, parents)").
			PageToken(pageToken).
			Do()

		if err != nil {
			return nil, fmt.Errorf("failed to list files: %w", err)
		}

		for _, f := range r.Files {
			if f.MimeType == "application/vnd.google-apps.folder" {
				continue
			}

			parentIDs := []string{}
			if len(f.Parents) > 0 {
				currentParent := f.Parents[0]
				for {
					if currentParent == "root" || currentParent == "" {
						break
					}
					parentIDs = append(parentIDs, currentParent)
					nextParent, ok := c.folderMap[currentParent]
					if !ok {
						break
					}
					currentParent = nextParent
				}
			}

			for i, j := 0, len(parentIDs)-1; i < j; i, j = i+1, j-1 {
				parentIDs[i], parentIDs[j] = parentIDs[j], parentIDs[i]
			}

			relPath := c.buildPath(parentIDs, f.Name)
			modifiedTime := time.Time{}
			if f.ModifiedTime != "" {
				var err error
				modifiedTime, err = time.Parse(time.RFC3339, f.ModifiedTime)
				if err != nil {
					modifiedTime = time.Time{}
				}
			}

			fileInfo := &FileInfo{
				ID:           f.Id,
				Name:         f.Name,
				Path:         relPath,
				MD5:          f.Md5Checksum,
				Size:         f.Size,
				ModifiedTime: modifiedTime,
				MimeType:      f.MimeType,
				IsFolder:     false,
				ParentID:     f.Parents[0],
			}

			files[relPath] = fileInfo
		}

		if r.NextPageToken == "" {
			break
		}
		pageToken = r.NextPageToken
	}

	return files, nil
}

func (c *Client) buildFolderMap(ctx context.Context) error {
	c.folderMap = make(map[string]string)

	pageToken := ""
	for {
		r, err := c.service.Files.List().
			Q("mimeType='application/vnd.google-apps.folder' and trashed=false").
			Spaces("drive").
			PageSize(1000).
			Fields("nextPageToken, files(id, name, parents)").
			PageToken(pageToken).
			Do()

		if err != nil {
			return fmt.Errorf("failed to list folders: %w", err)
		}

		for _, f := range r.Files {
			parentID := "root"
			if len(f.Parents) > 0 {
				parentID = f.Parents[0]
			}
			c.folderMap[f.Id] = parentID
		}

		if r.NextPageToken == "" {
			break
		}
		pageToken = r.NextPageToken
	}

	return nil
}

func (c *Client) buildPath(folderIDs []string, fileName string) string {
	if len(folderIDs) == 0 {
		return fileName
	}

	folderPath := c.buildFolderPath(folderIDs)
	if folderPath != "" {
		return folderPath + "/" + fileName
	}
	return fileName
}

func (c *Client) buildFolderPath(folderIDs []string) string {
	if len(folderIDs) == 0 {
		return ""
	}

	var folderNames []string
	for _, folderID := range folderIDs {
		r, err := c.service.Files.Get(folderID).Fields("name").Do()
		if err != nil {
			break
		}
		folderNames = append(folderNames, r.Name)
	}

	return filepath.Join(folderNames...)
}

func (c *Client) UploadFile(ctx context.Context, localPath, remotePath string) (string, error) {
	file, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}

	parentID, folderPath := c.getParentAndName(ctx, remotePath)

	folderID, err := c.EnsureFolderPath(ctx, parentID, folderPath)
	if err != nil {
		return "", err
	}

	driveFile := &drive.File{
		Name:     info.Name(),
		Parents: []string{folderID},
	}

	created, err := c.service.Files.Create(driveFile).Media(file).Do()
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	return created.Id, nil
}

func (c *Client) UpdateFile(ctx context.Context, fileID string, localPath string) error {
	file, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	_, err = c.service.Files.Update(fileID, nil).Media(file).Do()
	if err != nil {
		return fmt.Errorf("failed to update file: %w", err)
	}

	return nil
}

func (c *Client) DownloadFile(ctx context.Context, fileID, localPath string) error {
	resp, err := c.service.Files.Get(fileID).Download()
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	out, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func (c *Client) DeleteFile(ctx context.Context, fileID string) error {
	err := c.service.Files.Delete(fileID).Do()
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

func (c *Client) EnsureFolderPath(ctx context.Context, parentID, folderPath string) (string, error) {
	if parentID == "" {
		parentID = "root"
	}

	if folderPath == "" {
		return parentID, nil
	}

	parts := strings.Split(filepath.ToSlash(folderPath), "/")
	currentID := parentID

	for _, part := range parts {
		if part == "" {
			continue
		}

		newID, err := c.FindOrCreateFolder(ctx, part, currentID)
		if err != nil {
			return "", err
		}
		currentID = newID
	}

	return currentID, nil
}

func (c *Client) getParentAndName(ctx context.Context, filePath string) (string, string) {
	filePath = filepath.ToSlash(filePath)
	dir := filepath.Dir(filePath)

	parentID := "root"
	if c.rootFolder != "" {
		parts := strings.Split(c.rootFolder, "/")
		if len(parts) > 1 {
			parentFolder := strings.Join(parts[:len(parts)-1], "/")
			rootID, err := c.EnsureFolderPath(ctx, "root", parentFolder)
			if err == nil {
				parentID = rootID
			}
		} else {
			rootID, err := c.FindOrCreateFolder(ctx, c.rootFolder, "root")
			if err == nil {
				parentID = rootID
			}
		}
	}

	subFolderPath := ""
	if dir != "." && dir != "/" {
		subFolderPath = dir
	}

	return parentID, subFolderPath
}