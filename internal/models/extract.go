package models

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// extract 去掉官方归档的首层目录，仅提取常规文件；运行库使用版本化的实际文件，
// 归档中的符号链接不安装，避免链接穿越本机资源目录。
func extract(ctx context.Context, file, format, destination string) (resultErr error) {
	switch format {
	case "zip":
		archive, err := zip.OpenReader(file)
		if err != nil {
			return err
		}
		defer func() { resultErr = errors.Join(resultErr, archive.Close()) }()
		for _, member := range archive.File {
			if err := ctx.Err(); err != nil {
				return err
			}
			if !member.Mode().IsRegular() {
				continue
			}
			input, err := member.Open()
			if err != nil {
				return err
			}
			err = writeMember(destination, member.Name, input)
			if err := errors.Join(err, input.Close()); err != nil {
				return err
			}
		}
	case "tar.gz":
		input, err := os.Open(file)
		if err != nil {
			return err
		}
		defer func() { resultErr = errors.Join(resultErr, input.Close()) }()
		gzipReader, err := gzip.NewReader(input)
		if err != nil {
			return err
		}
		defer func() { resultErr = errors.Join(resultErr, gzipReader.Close()) }()
		reader := tar.NewReader(gzipReader)
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			header, err := reader.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return err
			}
			if header.Typeflag != tar.TypeReg {
				continue
			}
			if err := writeMember(destination, header.Name, reader); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported resource archive %q", format)
	}
	return nil
}

// writeMember 校验跨平台归档路径并以独占方式创建目标文件。
func writeMember(destination, name string, input io.Reader) (resultErr error) {
	normalized := strings.ReplaceAll(name, "\\", "/")
	normalized = strings.TrimPrefix(normalized, "./")
	_, relative, ok := strings.Cut(normalized, "/")
	if !ok || !filepath.IsLocal(filepath.FromSlash(normalized)) || !filepath.IsLocal(filepath.FromSlash(relative)) || strings.Contains(relative, ":") {
		return fmt.Errorf("unsafe runtime archive path %q", name)
	}
	target := filepath.Join(destination, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		return err
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	_, err = io.Copy(file, input)
	return err
}
