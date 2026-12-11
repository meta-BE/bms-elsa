package fileutil_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/meta-BE/bms-elsa/internal/domain/fileutil"
)

// setupMoveDirs は移動元・移動先フォルダを作成し、移動元に test.bms を置く
func setupMoveDirs(t *testing.T, srcContent string) (srcPath, destDir string) {
	t.Helper()
	tmpDir := t.TempDir()
	srcDir := filepath.Join(tmpDir, "src")
	destDir = filepath.Join(tmpDir, "dest")
	mustMkdir(t, srcDir)
	mustMkdir(t, destDir)
	srcPath = filepath.Join(srcDir, "test.bms")
	mustWriteFile(t, srcPath, srcContent)
	return srcPath, destDir
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("ファイルが存在するはず: %v", err)
		return
	}
	if string(got) != want {
		t.Errorf("%s の内容 = %q, want %q", path, got, want)
	}
}

func assertNotExist(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("ファイルが存在しないはず: %s", path)
	}
}

func TestMoveFileToFolder(t *testing.T) {
	srcPath, destDir := setupMoveDirs(t, "test content")

	result, err := fileutil.MoveFileToFolder(srcPath, destDir)
	if err != nil {
		t.Fatalf("MoveFileToFolder failed: %v", err)
	}
	if result != fileutil.MoveResultMoved {
		t.Errorf("result = %v, want MoveResultMoved", result)
	}

	assertFileContent(t, filepath.Join(destDir, "test.bms"), "test content")
	assertNotExist(t, srcPath)
}

func TestMoveFileToFolder_SameContent_SkipsAndRemovesSrc(t *testing.T) {
	srcPath, destDir := setupMoveDirs(t, "same")
	destPath := filepath.Join(destDir, "test.bms")
	mustWriteFile(t, destPath, "same")

	result, err := fileutil.MoveFileToFolder(srcPath, destDir)
	if err != nil {
		t.Fatalf("MoveFileToFolder failed: %v", err)
	}
	if result != fileutil.MoveResultSkipped {
		t.Errorf("result = %v, want MoveResultSkipped", result)
	}

	assertFileContent(t, destPath, "same")
	assertNotExist(t, srcPath)
}

func TestMoveFileToFolder_DifferentContent_KeepsBoth(t *testing.T) {
	tests := map[string]struct{ src, dest string }{
		"サイズが異なる":    {src: "new", dest: "existing"},
		"サイズだけ同じ":    {src: "aaaa", dest: "aaab"},
		"移動先が空":      {src: "new", dest: ""},
		"移動元が途中で途切れ": {src: "abc", dest: "abcdef"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			srcPath, destDir := setupMoveDirs(t, tt.src)
			destPath := filepath.Join(destDir, "test.bms")
			mustWriteFile(t, destPath, tt.dest)

			if _, err := fileutil.MoveFileToFolder(srcPath, destDir); err == nil {
				t.Error("エラーになるはず")
			}

			assertFileContent(t, srcPath, tt.src)
			assertFileContent(t, destPath, tt.dest)
		})
	}
}

// 導入済みファイル自身がドロップされた場合、削除すると唯一の実体が失われる
func TestMoveFileToFolder_SameFile_SkipsWithoutRemoving(t *testing.T) {
	t.Run("同じパス", func(t *testing.T) {
		srcPath, _ := setupMoveDirs(t, "only one")

		result, err := fileutil.MoveFileToFolder(srcPath, filepath.Dir(srcPath))
		if err != nil {
			t.Fatalf("MoveFileToFolder failed: %v", err)
		}
		if result != fileutil.MoveResultSkipped {
			t.Errorf("result = %v, want MoveResultSkipped", result)
		}
		assertFileContent(t, srcPath, "only one")
	})

	t.Run("シンボリックリンク経由の別パス", func(t *testing.T) {
		srcPath, _ := setupMoveDirs(t, "only one")
		linkDir := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(filepath.Dir(srcPath), linkDir); err != nil {
			t.Skipf("シンボリックリンクを作成できない環境: %v", err)
		}

		result, err := fileutil.MoveFileToFolder(srcPath, linkDir)
		if err != nil {
			t.Fatalf("MoveFileToFolder failed: %v", err)
		}
		if result != fileutil.MoveResultSkipped {
			t.Errorf("result = %v, want MoveResultSkipped", result)
		}
		assertFileContent(t, srcPath, "only one")
	})
}

func TestMoveFileToFolder_DestIsDirectory(t *testing.T) {
	srcPath, destDir := setupMoveDirs(t, "test")
	mustMkdir(t, filepath.Join(destDir, "test.bms"))

	if _, err := fileutil.MoveFileToFolder(srcPath, destDir); err == nil {
		t.Error("エラーになるはず")
	}
	assertFileContent(t, srcPath, "test")
}

func TestMoveFileToFolder_DestDirNotExist(t *testing.T) {
	srcPath, destDir := setupMoveDirs(t, "test")

	if _, err := fileutil.MoveFileToFolder(srcPath, filepath.Join(destDir, "nonexistent")); err == nil {
		t.Error("エラーになるはず")
	}
	assertFileContent(t, srcPath, "test")
}
