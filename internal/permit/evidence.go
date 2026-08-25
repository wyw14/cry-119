package permit

import (
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/wyw14/cry-119/internal/model"
)

type FileSealer struct {
	root string
	mu   sync.Mutex
}

func NewFileSealer(root string) *FileSealer {
	return &FileSealer{root: root}
}

func (sealer *FileSealer) Seal(evidence model.PatrolEvidence) (string, error) {
	sealer.mu.Lock()
	defer sealer.mu.Unlock()
	if evidence.ID == "" || evidence.ZoneID == "" || evidence.DebrisScan == "" {
		return "", errors.New("patrol evidence is incomplete")
	}
	if err := os.MkdirAll(sealer.root, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(sealer.root, evidence.ID+".scan")
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, []byte(evidence.DebrisScan), 0o644); err != nil {
		return "", err
	}
	file, err := os.OpenFile(temporary, os.O_RDWR, 0o644)
	if err != nil {
		return "", err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(temporary, path); err != nil {
		return "", err
	}
	return path, nil
}

func (sealer *FileSealer) Exists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

type FailingSealer struct {
	Err error
}

func (sealer FailingSealer) Seal(model.PatrolEvidence) (string, error) {
	if sealer.Err == nil {
		return "", errors.New("seal debris scan failed")
	}
	return "", sealer.Err
}
