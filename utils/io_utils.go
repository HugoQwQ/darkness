package utils

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	InputPath  = "./input/"
	OutputPath = "./output/"
)

func ClearOutput() error {
	if _, err := os.Stat(OutputPath); os.IsNotExist(err) {
		return os.MkdirAll(OutputPath, 0755)
	}
	entries, err := os.ReadDir(OutputPath)
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		if err := os.RemoveAll(OutputPath); err != nil {
			return err
		}
		return os.MkdirAll(OutputPath, 0755)
	}
	return nil
}

func DeleteDir(dst string) error {
	if _, err := os.Stat(dst); err == nil {
		return os.RemoveAll(dst)
	}
	return nil
}

func copyFileContent(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

func CopyFile(src, dst string) error {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	destFile := filepath.Join(dst, filepath.Base(src))
	return copyFileContent(src, destFile)
}

func copyDirRecursive(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())
		if entry.IsDir() {
			if err := copyDirRecursive(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFileContent(srcPath, dstPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func CopyDir(src, dst string) error {
	if _, err := os.Stat(dst); err == nil {
		if err := os.RemoveAll(dst); err != nil {
			return err
		}
	}
	return copyDirRecursive(src, dst)
}

func Copy(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return CopyDir(src, dst)
	}
	// dst is a file path, CopyFile expects dst to be a parent directory
	return CopyFile(src, filepath.Dir(dst))
}

func BuildAnyway(src string) error {
	dst, err := TurnOutputPath(src)
	if err != nil {
		return err
	}
	if filepath.Base(src) == "end_stone.png" {
		fmt.Fprintf(os.Stderr, "DEBUG BuildAnyway: src=%q dst=%q\n", src, dst)
	}
	return Copy(src, dst)
}

func TurnOutputPath(path string) (string, error) {
	rel, err := GetRelativePath(path, InputPath)
	if err != nil {
		return "", err
	}
	return filepath.Join(OutputPath, rel), nil
}

func GetRelativePath(path, start string) (string, error) {
	return filepath.Rel(start, path)
}

func GetParentPath(path string, depth ...int) string {
	d := 1
	if len(depth) > 0 && depth[0] > 0 {
		d = depth[0]
	}
	for i := 0; i < d; i++ {
		path = filepath.Dir(path)
	}
	return filepath.Clean(path)
}

func GetPacks() ([]string, error) {
	entries, err := os.ReadDir(InputPath)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		fullPath := filepath.Join(InputPath, name)
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(name), ".zip") {
			if err := Decompress(fullPath); err != nil {
				return nil, fmt.Errorf("failed to decompress %s: %w", name, err)
			}
		}
		names = append(names, name)
	}
	return names, nil
}

func GetPackPath(pack string) string {
	return filepath.Join(InputPath, pack)
}
