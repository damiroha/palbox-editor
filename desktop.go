package main

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type Desktop struct {
	ctx        context.Context
	dirty      atomic.Bool
	applying   atomic.Bool
	lastBackup atomic.Pointer[string]
}

func runDesktop() error {
	assets, err := fs.Sub(frontend, "web")
	if err != nil {
		return err
	}
	desktop := &Desktop{}
	return wails.Run(&options.App{
		Title: "팰박스 에디터", Width: 1244, Height: 853, MinWidth: 640, MinHeight: 520,
		BackgroundColour: options.NewRGB(242, 246, 253),
		AssetServer: &assetserver.Options{
			Assets: assets, Handler: routes("wails.localhost"),
			Middleware: func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					setContentPolicy(w)
					next.ServeHTTP(w, r)
				})
			},
		},
		OnStartup:     func(ctx context.Context) { desktop.ctx = ctx },
		OnBeforeClose: desktop.confirmClose,
		Bind:          []any{desktop},
	})
}

func setContentPolicy(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'")
}

func (d *Desktop) SetDirty(dirty bool) {
	d.dirty.Store(dirty)
}

func (d *Desktop) confirmClose(ctx context.Context) bool {
	if d.applying.Load() {
		return true
	}
	if !d.dirty.Load() {
		return false
	}
	answer, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Title: "팰박스 에디터", Type: runtime.QuestionDialog,
		Message: "저장하지 않은 변경 사항이 있습니다. 에디터를 닫을까요?",
		Buttons: []string{"Yes", "No"}, DefaultButton: "No", CancelButton: "No",
	})
	return err != nil || answer != "Yes"
}

func (d *Desktop) ApplyWorld(request exportRequest) (*worldApplyResult, error) {
	if !d.applying.CompareAndSwap(false, true) {
		return nil, errors.New("이미 월드에 변경을 적용하고 있습니다")
	}
	defer d.applying.Store(false)
	result, err := applyWorld(request)
	if err == nil {
		d.lastBackup.Store(&result.BackupPath)
	}
	return result, err
}

func (d *Desktop) OpenLastBackup() error {
	path := d.lastBackup.Load()
	if path == nil {
		return errors.New("이 세션에서 만든 백업이 없습니다")
	}
	return exec.Command("explorer.exe", *path).Start()
}

func (d *Desktop) PickWorld() (string, error) {
	return runtime.OpenFileDialog(d.ctx, runtime.OpenDialogOptions{
		Title: "Level.sav 열기", Filters: []runtime.FileFilter{{DisplayName: "팰월드 세이브", Pattern: "*.sav"}},
	})
}

func exportFileType(request exportRequest) (filename, contentType string) {
	for _, edit := range request.Actions {
		if edit.Kind == "playerRelic" {
			return "Palbox-edited.zip", "application/zip"
		}
	}
	return "Level.sav", "application/octet-stream"
}

func (d *Desktop) SaveEdited(request exportRequest) (string, error) {
	packed, err := exportWorld(request)
	if err != nil {
		return "", err
	}
	filename, _ := exportFileType(request)
	extension := filepath.Ext(filename)
	path, err := runtime.SaveFileDialog(d.ctx, runtime.SaveDialogOptions{
		Title: "팰월드 수정본 저장", DefaultFilename: filename,
		Filters: []runtime.FileFilter{{DisplayName: "팰월드 편집 결과", Pattern: "*" + extension}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(path), extension) {
		return "", errors.New("수정본 파일 이름 끝에 " + extension + " 확장자를 사용하세요")
	}
	if strings.EqualFold(filepath.Clean(path), filepath.Clean(request.Path)) || sameSaveFile(path, request.Path) {
		return "", errors.New("원본 세이브와 다른 위치에 수정본을 저장하세요")
	}
	if err := saveCopy(path, packed); err != nil {
		return "", err
	}
	return path, nil
}

func sameSaveFile(destination, source string) bool {
	old, err := os.Stat(source)
	if err != nil {
		return false
	}
	replacement, err := os.Stat(destination)
	return err == nil && os.SameFile(old, replacement)
}

func saveCopy(path string, content []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), "palbox-edited-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(content)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
