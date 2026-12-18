package atomicfile

import (
	"io/fs"
	"os"
	"path/filepath"
)

func Write(path string, data []byte, mode fs.FileMode) error {
	return WriteChecked(path, data, mode, nil)
}

func WriteChecked(path string, data []byte, mode fs.FileMode, check func(string) error) error {
	dir := filepath.Dir(path)
	file, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}

	temp := file.Name()
	fail := func(err error) error {
		_ = file.Close()
		_ = os.Remove(temp)
		return err
	}

	if err := file.Chmod(mode); err != nil {
		return fail(err)
	}
	if _, err := file.Write(data); err != nil {
		return fail(err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(temp)
		return err
	}
	if check != nil {
		if err := check(temp); err != nil {
			_ = os.Remove(temp)
			return err
		}
	}
	if err := os.Rename(temp, path); err != nil {
		_ = os.Remove(temp)
		return err
	}
	return nil
}
