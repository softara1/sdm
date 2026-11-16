package engine

import (
	"path/filepath"
	"strings"
)

// Category groups a download by its file extension, like the category
// tree in classic download managers.
type Category string

const (
	CatArchives  Category = "archives"
	CatDocuments Category = "documents"
	CatMusic     Category = "music"
	CatPrograms  Category = "programs"
	CatVideo     Category = "video"
	CatOther     Category = "other"
)

var catByExt = map[string]Category{
	".zip": CatArchives, ".rar": CatArchives, ".7z": CatArchives, ".tar": CatArchives,
	".gz": CatArchives, ".xz": CatArchives, ".bz2": CatArchives, ".iso": CatArchives,
	".pdf": CatDocuments, ".doc": CatDocuments, ".docx": CatDocuments, ".xls": CatDocuments,
	".xlsx": CatDocuments, ".ppt": CatDocuments, ".pptx": CatDocuments, ".txt": CatDocuments,
	".md": CatDocuments, ".odt": CatDocuments, ".csv": CatDocuments, ".epub": CatDocuments,
	".mp3": CatMusic, ".wav": CatMusic, ".ogg": CatMusic, ".flac": CatMusic,
	".m4a": CatMusic, ".aac": CatMusic, ".wma": CatMusic,
	".exe": CatPrograms, ".msi": CatPrograms, ".apk": CatPrograms, ".dmg": CatPrograms,
	".deb": CatPrograms, ".rpm": CatPrograms,
	".mp4": CatVideo, ".mkv": CatVideo, ".avi": CatVideo, ".mov": CatVideo,
	".webm": CatVideo, ".flv": CatVideo, ".wmv": CatVideo, ".m4v": CatVideo,
}

// Categorize maps a file name to its category; unknown types are CatOther.
func Categorize(filename string) Category {
	ext := strings.ToLower(filepath.Ext(filename))
	if c, ok := catByExt[ext]; ok {
		return c
	}
	return CatOther
}

// FolderName is the on-disk directory name for a category, matching the
// Arabic sidebar labels. Used when per-category folders are enabled.
func (c Category) FolderName() string {
	switch c {
	case CatArchives:
		return "مضغوطة"
	case CatDocuments:
		return "مستندات"
	case CatMusic:
		return "موسيقى"
	case CatPrograms:
		return "برامج"
	case CatVideo:
		return "فيديو"
	default:
		return "أخرى"
	}
}
