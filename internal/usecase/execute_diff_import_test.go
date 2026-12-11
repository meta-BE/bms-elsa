package usecase_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/meta-BE/bms-elsa/internal/usecase"
)

// setupDiffImport は「新規」「導入済み」「内容違い」の3ファイルの導入リクエストを作成する
func setupDiffImport(t *testing.T) (requests []usecase.ImportRequest, conflictPath string) {
	t.Helper()
	tmpDir := t.TempDir()
	srcDir := filepath.Join(tmpDir, "src")
	destDir := filepath.Join(tmpDir, "dest")
	files := map[string]string{
		filepath.Join(srcDir, "new.bms"):        "new",
		filepath.Join(srcDir, "installed.bms"):  "same",
		filepath.Join(destDir, "installed.bms"): "same",
		filepath.Join(srcDir, "conflict.bms"):   "v2",
		filepath.Join(destDir, "conflict.bms"):  "v1",
	}
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"new.bms", "installed.bms", "conflict.bms"} {
		requests = append(requests, usecase.ImportRequest{
			FilePath: filepath.Join(srcDir, name), DestFolder: destDir,
		})
	}
	return requests, filepath.Join(srcDir, "conflict.bms")
}

func countLogs(messages []string, keyword string) int {
	n := 0
	for _, m := range messages {
		if strings.Contains(m, keyword) {
			n++
		}
	}
	return n
}

func TestExecuteDiffImportUseCase_Execute(t *testing.T) {
	requests, conflictPath := setupDiffImport(t)
	uc := usecase.NewExecuteDiffImportUseCase(&mockLogger{}, false)

	result := uc.Execute(requests)

	if result.Success != 1 || result.Skipped != 1 || result.Failed != 1 {
		t.Errorf("success=%d skipped=%d failed=%d, want 1/1/1",
			result.Success, result.Skipped, result.Failed)
	}
	if want := []string{conflictPath}; !reflect.DeepEqual(result.FailedPaths, want) {
		t.Errorf("FailedPaths = %v, want %v", result.FailedPaths, want)
	}
	if len(result.Errors) != 1 {
		t.Errorf("Errors = %v, want 1件", result.Errors)
	}
}

// 同じバッチ内の同名ファイルは、1件目の導入によって2件目の移動先に同名ファイルが現れる
func TestExecuteDiffImportUseCase_SameNameInBatch(t *testing.T) {
	tmpDir := t.TempDir()
	destDir := filepath.Join(tmpDir, "dest")
	if err := os.MkdirAll(destDir, 0755); err != nil {
		t.Fatal(err)
	}
	var requests []usecase.ImportRequest
	for dir, content := range map[string]string{"a": "chart A", "b": "chart B"} {
		path := filepath.Join(tmpDir, dir, "diff.bms")
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		requests = append(requests, usecase.ImportRequest{FilePath: path, DestFolder: destDir})
	}

	result := usecase.NewExecuteDiffImportUseCase(&mockLogger{}, false).Execute(requests)

	if result.Success != 1 || result.Skipped != 0 || result.Failed != 1 {
		t.Errorf("success=%d skipped=%d failed=%d, want 1/0/1",
			result.Success, result.Skipped, result.Failed)
	}
	if _, err := os.Stat(requests[1].FilePath); err != nil {
		t.Errorf("導入されなかった譜面が残っているはず: %v", err)
	}
}

func TestExecuteDiffImportUseCase_LogsSkip(t *testing.T) {
	tests := map[string]struct {
		fileLog bool
		keyword string
	}{
		"サマリーログ":  {fileLog: false, keyword: "IMPORT skipped: 1 files"},
		"ファイル別ログ": {fileLog: true, keyword: "SKIP " /* 直後に移動元パスが続く */},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			requests, _ := setupDiffImport(t)
			logger := &mockLogger{}

			usecase.NewExecuteDiffImportUseCase(logger, tt.fileLog).Execute(requests)

			if n := countLogs(logger.messages, tt.keyword); n != 1 {
				t.Errorf("%q を含むログが%d件, want 1件: %v", tt.keyword, n, logger.messages)
			}
		})
	}
}
