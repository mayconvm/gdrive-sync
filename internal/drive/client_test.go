package drive

import (
	"path/filepath"
	"testing"
)

func TestBuildPathLogic(t *testing.T) {
	tests := []struct {
		name       string
		folderIDs  []string
		fileName   string
		want       string
	}{
		{
			name:      "no folders",
			folderIDs: []string{},
			fileName:  "file.txt",
			want:      "file.txt",
		},
		{
			name:      "one folder",
			folderIDs: []string{"folder1"},
			fileName:  "file.txt",
			want:      "folder1/file.txt",
		},
		{
			name:      "two folders - Backup/vps",
			folderIDs: []string{"Backup", "vps"},
			fileName:  "file.txt",
			want:      "Backup" + string(filepath.Separator) + "vps/file.txt",
		},
		{
			name:      "three folders",
			folderIDs: []string{"root", "folder1", "folder2"},
			fileName:  "file.txt",
			want:      "root" + string(filepath.Separator) + "folder1/folder2/file.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildPathFromNames(tt.folderIDs, tt.fileName)
			if got != tt.want {
				t.Errorf("buildPathFromNames() = %v, want %v", got, tt.want)
			}
		})
	}
}

func buildPathFromNames(folderNames []string, fileName string) string {
	if len(folderNames) == 0 {
		return fileName
	}

	folderPath := filepath.Join(folderNames...)
	if folderPath != "" {
		return folderPath + "/" + fileName
	}
	return fileName
}

func TestBuildFolderPathLogic(t *testing.T) {
	tests := []struct {
		name       string
		folderIDs  []string
		want       string
	}{
		{
			name:      "no folders",
			folderIDs: []string{},
			want:      "",
		},
		{
			name:      "one folder",
			folderIDs: []string{"Backup"},
			want:      "Backup",
		},
		{
			name:      "two folders",
			folderIDs: []string{"Backup", "vps"},
			want:      "Backup" + string(filepath.Separator) + "vps",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildFolderPathFromNames(tt.folderIDs)
			if got != tt.want {
				t.Errorf("buildFolderPathFromNames() = %v, want %v", got, tt.want)
			}
		})
	}
}

func buildFolderPathFromNames(folderNames []string) string {
	if len(folderNames) == 0 {
		return ""
	}
	return filepath.Join(folderNames...)
}
