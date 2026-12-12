package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/sys/windows"
)

type backupEntry struct {
	ID    string   `json:"id"`
	Files []string `json:"files"`
}

func backupWorldDir(path string) (string, string, error) {
	path, err := levelSavePath(path)
	if err != nil {
		return "", "", err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", "", err
	}
	root, err := backupRoot()
	if err != nil {
		return "", "", err
	}
	hash := sha256.Sum256([]byte(strings.ToLower(path)))
	return path, filepath.Join(root, fmt.Sprintf("%s-%x", filepath.Base(filepath.Dir(path)), hash[:6])), nil
}

func listBackupFiles(dir string) ([]string, error) {
	files := []string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return errors.New("백업에 바로가기가 포함되어 있습니다")
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil || !filepath.IsLocal(rel) {
			return errors.New("잘못된 백업 경로입니다")
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if !(len(parts) == 1 && strings.EqualFold(parts[0], "Level.sav")) && !(len(parts) == 2 && strings.EqualFold(parts[0], "Players") && strings.EqualFold(filepath.Ext(parts[1]), ".sav")) {
			return errors.New("백업에 예상하지 못한 파일이 있습니다")
		}
		if !entry.Type().IsRegular() {
			return errors.New("일반 파일이 아닌 백업 항목입니다")
		}
		files = append(files, rel)
		return nil
	})
	return files, err
}

func (d *Desktop) ListBackups(path string) ([]backupEntry, error) {
	_, dir, err := backupWorldDir(path)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []backupEntry{}, nil
	}
	if err != nil {
		return nil, err
	}
	result := []backupEntry{}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		files, err := listBackupFiles(filepath.Join(dir, entry.Name()))
		if err == nil && len(files) > 0 {
			result = append(result, backupEntry{entry.Name(), files})
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID > result[j].ID })
	return result, nil
}

func (d *Desktop) RestoreBackup(path, digest, id string) (*worldApplyResult, error) {
	if !d.applying.CompareAndSwap(false, true) {
		return nil, errors.New("이미 적용 중입니다")
	}
	defer d.applying.Store(false)
	level, dir, err := backupWorldDir(path)
	if err != nil {
		return nil, err
	}
	if filepath.Base(id) != id || id == "." || id == "" {
		return nil, errors.New("잘못된 백업입니다")
	}
	info, err := os.Lstat(filepath.Join(dir, id))
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("백업 폴더를 찾을 수 없습니다")
	}
	if err := checkPalworldStopped(); err != nil {
		return nil, err
	}
	lock, err := lockWorld(dir)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(lock)
	levelData, err := os.ReadFile(level)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(levelData)) != digest {
		return nil, errors.New("월드가 변경되었습니다. 다시 열어 주세요")
	}
	prepared := &preparedWorld{level: preparedSave{path: level, digest: digest}}
	files, err := listBackupFiles(filepath.Join(dir, id))
	if err != nil || len(files) == 0 {
		return nil, errors.New("복원할 백업 파일이 없습니다")
	}
	for _, rel := range files {
		src := filepath.Join(dir, id, rel)
		dest := filepath.Join(filepath.Dir(level), rel)
		resolved, err := filepath.EvalSymlinks(dest)
		if err != nil || !strings.EqualFold(filepath.Clean(resolved), filepath.Clean(dest)) {
			return nil, fmt.Errorf("복원 대상 확인 실패: %s", rel)
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return nil, err
		}
		current, err := os.ReadFile(dest)
		if err != nil {
			return nil, err
		}
		file := preparedSave{path: dest, digest: fmt.Sprintf("%x", sha256.Sum256(current)), data: data}
		if strings.EqualFold(rel, "Level.sav") {
			prepared.level, prepared.levelChanged = file, true
		} else {
			prepared.players = append(prepared.players, file)
		}
	}
	result, err := applyPrepared(prepared, dir, checkPalworldStopped)
	if err == nil {
		d.lastBackup.Store(&result.BackupPath)
	}
	return result, err
}
