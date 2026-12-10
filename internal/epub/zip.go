package epub

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"strings"
)

// openZip reads the epub's central directory; the data stays in memory, no
// file is ever opened here.
func openZip(data []byte) (map[string]*zip.File, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	return zipFiles(zr), nil
}

// zipFiles indexes the entries by their cleaned path, the same normalization
// resolveHref applies, so lookups stay exact. Directory entries and duplicate
// names are skipped.
func zipFiles(zr *zip.Reader) map[string]*zip.File {
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "/") {
			continue
		}
		name := path.Clean(strings.TrimSpace(f.Name))
		if _, ok := files[name]; !ok {
			files[name] = f
		}
	}
	return files
}

func readZipFile(files map[string]*zip.File, name string) ([]byte, error) {
	f, ok := files[name]
	if !ok {
		return nil, fmt.Errorf("missing %s", name)
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(r)
	closeErr := r.Close()
	if err != nil {
		return nil, err
	}
	return data, closeErr
}
