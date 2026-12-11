package fileutil

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// MoveResult は MoveFileToFolder の結果
type MoveResult int

const (
	MoveResultMoved   MoveResult = iota // 移動した
	MoveResultSkipped                   // 移動先に同じファイルが既にあるため移動しなかった
)

// MoveFileToFolder はファイルを指定フォルダに移動する。
// 移動先に同名かつ同内容のファイルがあれば導入済みとみなし、移動元を削除してスキップ扱いにする。
// 同名で内容が異なる場合は、どちらを残すべきか判断できないためエラーを返し、両方を残す。
func MoveFileToFolder(srcPath, destFolder string) (MoveResult, error) {
	if _, err := os.Stat(destFolder); err != nil {
		return 0, fmt.Errorf("移動先フォルダが存在しません: %s (%w)", destFolder, err)
	}

	destPath := filepath.Join(destFolder, filepath.Base(srcPath))

	destInfo, err := os.Stat(destPath)
	if err == nil {
		return skipExisting(srcPath, destPath, destInfo)
	}
	// 存在の有無が不明なまま進むと、既存ファイルを上書きする恐れがある
	if !os.IsNotExist(err) {
		return 0, fmt.Errorf("移動先の確認に失敗: %w", err)
	}

	if err := copyFile(srcPath, destPath); err != nil {
		os.Remove(destPath)
		return 0, fmt.Errorf("ファイルコピーに失敗: %w", err)
	}

	if err := os.Remove(srcPath); err != nil {
		return 0, fmt.Errorf("コピー元の削除に失敗: %w", err)
	}

	return MoveResultMoved, nil
}

// skipExisting は移動先に同名ファイルが存在する場合の処理を行う
func skipExisting(srcPath, destPath string, destInfo os.FileInfo) (MoveResult, error) {
	srcInfo, err := os.Stat(srcPath)
	if err != nil {
		return 0, fmt.Errorf("移動元の確認に失敗: %w", err)
	}

	// 導入済みファイル自身が指定された場合、削除すると唯一の実体が失われる。
	// リンクや大文字小文字の違いで別パスに見えることがあるため、パス文字列では比較しない
	if os.SameFile(srcInfo, destInfo) {
		return MoveResultSkipped, nil
	}

	same, err := sameContent(srcPath, destPath, srcInfo, destInfo)
	if err != nil {
		return 0, fmt.Errorf("移動先の同名ファイルとの比較に失敗: %w", err)
	}
	if !same {
		return 0, fmt.Errorf("移動先に内容の異なる同名ファイルが既に存在します: %s", destPath)
	}

	if err := os.Remove(srcPath); err != nil {
		return 0, fmt.Errorf("移動元の削除に失敗: %w", err)
	}
	return MoveResultSkipped, nil
}

func sameContent(pathA, pathB string, infoA, infoB os.FileInfo) (bool, error) {
	if !infoA.Mode().IsRegular() || !infoB.Mode().IsRegular() || infoA.Size() != infoB.Size() {
		return false, nil
	}
	a, err := os.ReadFile(pathA)
	if err != nil {
		return false, err
	}
	b, err := os.ReadFile(pathB)
	if err != nil {
		return false, err
	}
	return bytes.Equal(a, b), nil
}

func copyFile(src, dst string) error {
	sf, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sf.Close()

	df, err := os.Create(dst)
	if err != nil {
		return err
	}

	if _, err := io.Copy(df, sf); err != nil {
		df.Close()
		return err
	}

	return df.Close()
}
