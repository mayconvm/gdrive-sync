package local

import (
	"crypto/md5"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type FileInfo struct {
	Path         string
	Name         string
	MD5          string
	Size         int64
	ModifiedTime time.Time
	IsFolder     bool
}

type Scanner struct {
	RootPath        string
	ignorePatterns []string
	LastScan        map[string]*FileInfo
}

func New(rootPath string, ignorePatterns []string) *Scanner {
	return &Scanner{
		RootPath:        rootPath,
		ignorePatterns: ignorePatterns,
	}
}

func (s *Scanner) Scan() (map[string]*FileInfo, error) {
	files := make(map[string]*FileInfo)
	s.LastScan = make(map[string]*FileInfo)

	err := filepath.Walk(s.RootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(s.RootPath, path)
		if err != nil {
			return err
		}

		if relPath == "." {
			return nil
		}

		if s.shouldIgnore(relPath) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if info.IsDir() {
			return nil
		}

		fileInfo, err := s.getFileInfo(path, info, relPath)
		if err != nil {
			return err
		}

		files[relPath] = fileInfo
		s.LastScan[relPath] = fileInfo
		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

func (s *Scanner) getFileInfo(path string, info os.FileInfo, relPath string) (*FileInfo, error) {
	md5Hash, err := s.calculateMD5(path)
	if err != nil {
		return nil, err
	}

	return &FileInfo{
		Path:         relPath,
		Name:         info.Name(),
		MD5:          md5Hash,
		Size:         info.Size(),
		ModifiedTime: info.ModTime(),
		IsFolder:     false,
	}, nil
}

func (s *Scanner) calculateMD5(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func (s *Scanner) shouldIgnore(path string) bool {
	for _, pattern := range s.ignorePatterns {
		if strings.HasPrefix(pattern, "*") {
			suffix := pattern[1:]
			if strings.HasSuffix(path, suffix) {
				return true
			}
		} else if strings.HasPrefix(pattern, "/") {
			cleanPattern := filepath.Clean(pattern)
			if cleanPattern == filepath.Clean(path) {
				return true
			}
		} else if strings.HasPrefix(pattern, "**/") {
			rest := strings.TrimPrefix(pattern, "**/")
			if strings.Contains(path, rest) {
				return true
			}
		} else {
			parts := strings.Split(pattern, "/")
			if len(parts) > 1 {
				for i := 0; i < len(parts)-1; i++ {
					dirPart := filepath.Join(parts[:i+1]...)
					if dirPart == "." || dirPart == "" {
						continue
					}
					current := strings.Join(strings.Split(path, string(filepath.Separator))[:i+1], string(filepath.Separator))
					if current == dirPart {
						return true
					}
				}
			} else if path == pattern {
				return true
			}
		}
	}

	return false
}

func (s *Scanner) CreateDirectory(path string) error {
	return os.MkdirAll(path, 0755)
}

func (s *Scanner) WriteFile(localPath string, data io.Reader) error {
	dir := filepath.Dir(localPath)
	if err := s.CreateDirectory(dir); err != nil {
		return err
	}

	out, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, data)
	return err
}

func (s *Scanner) DeleteFile(path string) error {
	return os.Remove(path)
}

func (s *Scanner) GetFileInfo(path string) (*FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	relPath, err := filepath.Rel(s.RootPath, path)
	if err != nil {
		return nil, err
	}

	return s.getFileInfo(path, info, relPath)
}