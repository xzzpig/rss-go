package fs

import (
	"io/fs"
	"path"
	"strings"
)

// ParentFS 是一个 fs.FS 的包装，允许通过虚拟的父目录路径访问底层文件系统
// 例如，如果 parentPath 是 "a/b/c"，那么访问 "a/b/c/d/e.txt" 会转发到底层 FS 的 "d/e.txt"
type ParentFS struct {
	fs         fs.FS
	parentPath string
}

// NewParentFS 创建一个新的 ParentFS 实例
func NewParentFS(fsys fs.FS, parentPath string) fs.FS {
	// 标准化父路径，去掉前导和尾随斜杠
	parentPath = path.Clean(parentPath)
	if parentPath == "." {
		return fsys
	} else {
		parentPath = parentPath + "/"
	}

	return &ParentFS{
		fs:         fsys,
		parentPath: parentPath,
	}
}

// Open 实现 fs.FS 接口
func (pfs *ParentFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}

	if name == pfs.parentPath || name+"/" == pfs.parentPath {
		// 如果请求的是父路径本身，返回一个空目录
		return pfs.fs.Open(".")
	}

	// 检查路径是否带有父路径前缀
	if !strings.HasPrefix(name, pfs.parentPath) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}

	// 去掉前缀，获取实际路径
	actualPath := name[len(pfs.parentPath):]
	if actualPath == "" {
		actualPath = "."
	}

	// actualPath = strings.TrimPrefix(actualPath, "/")

	return pfs.fs.Open(actualPath)
}

// ReadDir 实现 fs.ReadDirFS 接口
func (pfs *ParentFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrInvalid}
	}

	// 如果请求的是父路径本身
	if name == pfs.parentPath || name == strings.TrimSuffix(pfs.parentPath, "/") {
		// 获取根目录内容
		return fs.ReadDir(pfs.fs, ".")
	}

	// 检查路径是否带有父路径前缀
	if !strings.HasPrefix(name, pfs.parentPath) {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}

	// 去掉前缀，获取实际路径
	actualPath := name[len(pfs.parentPath):]
	if actualPath == "" {
		actualPath = "."
	}

	return fs.ReadDir(pfs.fs, actualPath)
}

// ReadFile 实现 fs.ReadFileFS 接口
func (pfs *ParentFS) ReadFile(name string) ([]byte, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "readfile", Path: name, Err: fs.ErrInvalid}
	}

	// 检查路径是否带有父路径前缀
	if !strings.HasPrefix(name, pfs.parentPath) {
		return nil, &fs.PathError{Op: "readfile", Path: name, Err: fs.ErrNotExist}
	}

	// 去掉前缀，获取实际路径
	actualPath := name[len(pfs.parentPath):]
	if actualPath == "" {
		actualPath = "."
	}

	return fs.ReadFile(pfs.fs, actualPath)
}

// Sub 实现 fs.SubFS 接口
func (pfs *ParentFS) Sub(dir string) (fs.FS, error) {
	if !fs.ValidPath(dir) {
		return nil, &fs.PathError{Op: "sub", Path: dir, Err: fs.ErrInvalid}
	}

	// 如果请求的是父路径的子目录
	if strings.HasPrefix(dir, pfs.parentPath) {
		// 去掉前缀，获取实际路径
		actualPath := dir[len(pfs.parentPath):]
		if actualPath == "" {
			actualPath = "."
		}

		subFS, err := fs.Sub(pfs.fs, actualPath)
		if err != nil {
			return nil, err
		}
		return NewParentFS(subFS, ""), nil
	}

	// 如果父路径是请求路径的前缀部分（即请求的是一个更高层次的目录）
	if strings.HasPrefix(pfs.parentPath, dir+"/") {
		// 计算剩余的父路径
		remainingParent := pfs.parentPath[len(dir)+1:]
		return NewParentFS(pfs.fs, remainingParent), nil
	}

	return nil, &fs.PathError{Op: "sub", Path: dir, Err: fs.ErrNotExist}
}
