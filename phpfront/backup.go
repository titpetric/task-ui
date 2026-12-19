package phpfront

import "github.com/titpetric/phpscript/model"

// BackupFile is one whole-instance backup archive in the data directory.
type BackupFile struct {
	Name string
	Size int64
}

// backups is the whole-instance backups as a PHP array, newest first.
func backups(files []BackupFile) *model.Array {
	out := model.NewArraySize(len(files))
	for _, file := range files {
		out.Append(phpMap("name", file.Name, "size", file.Size))
	}
	return out
}
