package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type worldApplyResult struct {
	BackupPath string `json:"backupPath"`
	Files      int    `json:"files"`
}

func applyWorld(request exportRequest) (*worldApplyResult, error) {
	path, err := levelSavePath(request.Path)
	if err != nil {
		return nil, err
	}
	request.Path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if err := checkPalworldStopped(); err != nil {
		return nil, err
	}
	base, err := backupRoot()
	if err != nil {
		return nil, err
	}
	worldID := sha256.Sum256([]byte(strings.ToLower(request.Path)))
	backupDir := filepath.Join(base, fmt.Sprintf("%s-%x", filepath.Base(filepath.Dir(request.Path)), worldID[:6]))
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return nil, err
	}
	lock, err := lockWorld(backupDir)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(lock)
	prepared, err := prepareWorld(request)
	if err != nil {
		return nil, err
	}
	return applyPrepared(prepared, backupDir, checkPalworldStopped)
}

func backupRoot() (string, error) {
	local := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(local) {
		return "", errors.New("로컬 앱 데이터 폴더를 찾을 수 없습니다")
	}
	return filepath.Join(local, "PalboxEditor", "Backups"), nil
}

func lockWorld(backupDir string) (windows.Handle, error) {
	path, err := windows.UTF16PtrFromString(filepath.Join(backupDir, ".apply.lock"))
	if err != nil {
		return windows.InvalidHandle, err
	}
	handle, err := windows.CreateFile(path, windows.GENERIC_WRITE|windows.DELETE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_TEMPORARY|windows.FILE_FLAG_DELETE_ON_CLOSE, 0)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return windows.InvalidHandle, errors.New("이 월드에 변경을 적용 중이거나 백업 폴더를 쓸 수 없습니다")
	}
	return handle, err
}

func checkPalworldStopped() error {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return fmt.Errorf("팰월드 실행 상태 확인: %w", err)
	}
	defer windows.CloseHandle(snapshot)
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		switch strings.ToLower(windows.UTF16ToString(entry.ExeFile[:])) {
		case "palworld.exe", "palworld-wingdk-shipping.exe", "palworld-win64-shipping.exe", "palserver.exe", "palserver-win64-shipping.exe":
			return errors.New("팰월드 또는 전용 서버를 완전히 종료한 뒤 월드를 다시 열어 적용하세요")
		}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return fmt.Errorf("팰월드 실행 상태 확인: %w", err)
	}
	return nil
}

type stagedSave struct {
	preparedSave
	backup, temporary string
}

// Apply each file from the same directory as its destination. Backups and all
// staged bytes are written before the first replacement. Restore committed
// files in reverse order if a later replacement cannot be made.
func applyPrepared(prepared *preparedWorld, backupDir string, beforeCommit func() error) (*worldApplyResult, error) {
	levelDir := filepath.Dir(prepared.level.path)
	files := append([]preparedSave(nil), prepared.players...)
	if prepared.levelChanged {
		files = append(files, prepared.level)
	}
	backup, err := os.MkdirTemp(backupDir, time.Now().Format("2006-01-02_15-04-05")+"-")
	if err != nil {
		return nil, err
	}
	staged := make([]stagedSave, 0, len(files))
	defer func() {
		for _, file := range staged {
			_ = os.Remove(file.temporary)
		}
	}()
	for _, file := range files {
		original, err := readCurrentSave(file)
		if err != nil {
			return nil, err
		}
		relative, err := filepath.Rel(levelDir, file.path)
		if err != nil || !filepath.IsLocal(relative) {
			return nil, errors.New("월드 폴더 밖의 파일에는 적용할 수 없습니다")
		}
		backupFile := filepath.Join(backup, relative)
		if err := os.MkdirAll(filepath.Dir(backupFile), 0o700); err != nil {
			return nil, err
		}
		if err := writeBackup(backupFile, original); err != nil {
			return nil, fmt.Errorf("%s 백업 실패: %w", relative, err)
		}
		temporary, err := stageSave(file.path, file.data)
		if err != nil {
			return nil, err
		}
		staged = append(staged, stagedSave{file, backupFile, temporary})
	}
	if !prepared.levelChanged {
		if _, err := readCurrentSave(prepared.level); err != nil {
			return nil, err
		}
	}
	if err := beforeCommit(); err != nil {
		return nil, err
	}
	for index, file := range staged {
		_, err := readCurrentSave(file.preparedSave)
		if err == nil {
			err = replaceSave(file.temporary, file.path)
		}
		if err != nil {
			if restoreErr := restoreSaves(staged[:index]); restoreErr != nil {
				return nil, fmt.Errorf("적용과 자동 복원에 실패했습니다. 백업: %s — %w", backup, errors.Join(err, restoreErr))
			}
			return nil, fmt.Errorf("변경을 적용하지 못했습니다. 백업: %s — %w", backup, err)
		}
	}
	return &worldApplyResult{BackupPath: backup, Files: len(staged)}, nil
}

func readCurrentSave(file preparedSave) ([]byte, error) {
	data, err := os.ReadFile(file.path)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != file.digest {
		return nil, fmt.Errorf("%s 파일이 변경되었습니다. 월드를 다시 열어 주세요", filepath.Base(file.path))
	}
	return data, nil
}

func writeBackup(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	return syncSave(file, content)
}

func stageSave(path string, content []byte) (string, error) {
	file, err := os.CreateTemp(filepath.Dir(path), ".palbox-*.tmp")
	if err != nil {
		return "", err
	}
	if err := syncSave(file, content); err != nil {
		_ = os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

func syncSave(file *os.File, data []byte) error {
	_, err := file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	return errors.Join(err, file.Close())
}

func replaceSave(temporary, destination string) error {
	from, err := windows.UTF16PtrFromString(temporary)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(from, to, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}

func restoreSaves(files []stagedSave) error {
	var result error
	for i := len(files) - 1; i >= 0; i-- {
		file := files[i]
		// A file another program has touched since the commit belongs to that
		// program. Keep the backup instead of rolling over those newer bytes.
		expected := preparedSave{path: file.path, digest: fmt.Sprintf("%x", sha256.Sum256(file.data))}
		_, err := readCurrentSave(expected)
		if err == nil {
			var original []byte
			original, err = os.ReadFile(file.backup)
			if err == nil {
				var path string
				path, err = stageSave(file.path, original)
				if err == nil {
					err = replaceSave(path, file.path)
					_ = os.Remove(path)
				}
			}
		}
		result = errors.Join(result, err)
	}
	return result
}
