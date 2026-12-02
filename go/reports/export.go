package reports

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Export renders the report like Write and saves it in the directory dir, in a file named by Report.Filename at the
// instant opts.Now returns (time.Now when it is nil). The same instant is recorded in the document properties. It
// returns the full path of the file.
//
// The workbook is rendered, and encrypted when opts.Password is set, completely in memory before the file is created,
// so a failed export never leaves a plain or partial file behind: a password that is too long, a missing builder or a
// builder error all fail before anything touches the disk, and a failure while writing removes the file. An existing
// file of the same name is replaced, and a warning says so. The directory must exist.
func (r Report) Export(dir string, opts ExportOptions) (path string, res Result, err error) {
	at := opts.now()
	opts.Now = func() time.Time { return at }

	data, res, err := r.render(opts)
	if err != nil {
		return "", Result{}, err
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", Result{}, fmt.Errorf("resolve directory %q: %w", dir, err)
	}

	path = filepath.Join(abs, r.Filename(at))

	replaced, err := exportSave(path, data)
	if err != nil {
		return "", Result{}, err
	}

	if replaced {
		res.Warnings = append(res.Warnings, Warning{Message: fmt.Sprintf("file %s already exists, overwriting it", path)})
	}

	return path, res, nil
}

// exportSave writes data to path in one go. An existing file is removed first, so a symbolic link is replaced rather
// than written through. It reports whether it replaced a file. When the write fails the file is removed.
func exportSave(path string, data []byte) (replaced bool, err error) {
	if err = os.Remove(path); err == nil {
		replaced = true
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("remove existing file: %w", err)
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return false, fmt.Errorf("create file: %w", err)
	}

	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		_ = os.Remove(path)

		return false, fmt.Errorf("write file %s: %w", path, err)
	}

	return replaced, nil
}
