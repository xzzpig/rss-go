package util

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

// ProgressCallback 定义进度回调函数的类型
// 参数:
//   - name: 下载文件的名称
//   - bytesRead: 已下载的字节数
//   - totalSize: 文件总大小（可能为-1表示未知大小）
//   - progress: 下载进度百分比（0-100）
type ProgressCallback func(name string, bytesRead int64, totalSize int64, progress float64)

// throttledCallback 带时间间隔控制的回调包装器
type throttledCallback struct {
	callback    ProgressCallback // 原始回调函数
	minInterval time.Duration    // 最小回调间隔
	lastCall    time.Time        // 上次调用时间
}

// NewThrottledCallback 创建一个新的带时间间隔控制的回调包装器
// 参数:
//   - callback: 原始回调函数
//   - minInterval: 最小回调间隔
//
// 返回:
//   - 包装后的回调函数
func NewThrottledCallback(callback ProgressCallback, minInterval time.Duration) *throttledCallback {
	return &throttledCallback{
		callback:    callback,
		minInterval: minInterval,
		lastCall:    time.Time{}, // 零值，确保首次调用不会被跳过
	}
}

// Call 调用回调函数，但会根据时间间隔控制是否实际执行
// 参数与ProgressCallback相同
// 返回: 是否实际调用了回调函数
func (tc *throttledCallback) Call(name string, bytesRead int64, totalSize int64, progress float64) bool {
	now := time.Now()

	// 如果距离上次调用时间未达到最小间隔，则跳过本次调用
	if !tc.lastCall.IsZero() && now.Sub(tc.lastCall) < tc.minInterval {
		return false
	}

	// 更新上次调用时间并执行回调
	tc.lastCall = now
	tc.callback(name, bytesRead, totalSize, progress)
	return true
}

// progressReader 进度报告器结构体，用于报告下载进度
type progressReader struct {
	reader    io.Reader
	totalSize int64
	bytesRead int64
	name      string
	callback  ProgressCallback
}

// Read 实现io.Reader接口，读取数据并报告进度
func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)

	if n > 0 && pr.callback != nil {
		pr.bytesRead += int64(n)

		// 直接调用回调函数，让调用者自己决定如何控制回调频率
		var progress float64
		if pr.totalSize > 0 {
			progress = float64(pr.bytesRead) / float64(pr.totalSize) * 100
		} else {
			progress = -1 // 表示未知进度
		}

		pr.callback(pr.name, pr.bytesRead, pr.totalSize, progress)
	}

	return n, err
}

// newProgressReader 创建一个新的进度读取器
// 参数:
//   - reader: 底层的io.Reader
//   - totalSize: 文件总大小（可能为-1表示未知大小）
//   - name: 下载文件的名称（用于进度回调）
//   - callback: 进度回调函数（可以为nil，表示不报告进度）
//
// 返回:
//   - progressReader实例
func newProgressReader(reader io.Reader, totalSize int64, name string, callback ProgressCallback) *progressReader {
	return &progressReader{
		reader:    reader,
		totalSize: totalSize,
		bytesRead: 0,
		name:      name,
		callback:  callback,
	}
}

// DownloadFileOptions 下载文件的选项配置
// 包含URL、目标路径、超时设置等参数
type DownloadFileOptions struct {
	// 必需参数
	URL      string // 文件下载URL(必填)
	DestPath string // 目标保存路径(必填)

	// 可选参数
	Timeout  time.Duration    // 超时时间(可选，默认为30秒)
	Name     string           // 文件名称，用于进度回调(可选，默认使用URL的最后一部分)
	Progress ProgressCallback // 进度回调函数(可选)
	ProxyURL string           // 代理服务器URL(可选)，支持http、https、socks5等格式
}

// DownloadFile 下载文件到指定路径
// 参数:
//   - ctx: 上下文
//   - opts: 下载选项配置
//
// 返回:
//   - 下载的文件大小
//   - 可能的错误
func DownloadFile(ctx context.Context, opts DownloadFileOptions) (int64, error) {
	// 参数校验
	if opts.URL == "" {
		return 0, errors.New("URL is required")
	}
	if opts.DestPath == "" {
		return 0, errors.New("destination path is required")
	}

	// 设置默认值
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	name := opts.Name
	if name == "" {
		// 从URL中提取文件名
		parts := strings.Split(opts.URL, "/")
		if len(parts) > 0 {
			name = parts[len(parts)-1]
		}
		if name == "" {
			name = "download"
		}
	}

	// 创建临时文件
	tmpFile := opts.DestPath + ".tmp"
	file, err := os.Create(tmpFile)
	if err != nil {
		return 0, errors.Join(errors.New("failed to create temporary file"), err)
	}
	defer file.Close()

	// 创建resty客户端
	client := resty.New()

	// 设置超时
	client.SetTimeout(timeout)

	// 使用上下文
	request := client.R().SetContext(ctx)

	// 如果有代理设置
	if opts.ProxyURL != "" {
		client.SetProxy(opts.ProxyURL)
	}

	// 发起请求并直接下载
	resp, err := request.
		SetDoNotParseResponse(true). // 不自动解析响应，以便手动处理响应流
		Get(opts.URL)

	if err != nil {
		os.Remove(tmpFile) // 删除临时文件
		return 0, errors.Join(errors.New("failed to download file"), err)
	}

	// 确保响应体被关闭
	if resp.RawBody() != nil {
		defer resp.RawBody().Close()
	}

	if resp.StatusCode() != http.StatusOK {
		os.Remove(tmpFile) // 删除临时文件
		return 0, fmt.Errorf("failed to download file, status code: %d", resp.StatusCode())
	}

	// 获取文件总大小用于进度报告
	contentLength := resp.Size()

	var reader io.Reader = resp.RawBody()

	// 使用进度读取器包装响应体
	if opts.Progress != nil {
		reader = newProgressReader(
			resp.RawBody(),
			contentLength,
			name,
			opts.Progress,
		)
	}

	// 将响应内容写入文件，同时报告进度
	written, err := io.Copy(file, reader)
	if err != nil {
		os.Remove(tmpFile) // 删除临时文件
		return 0, errors.Join(errors.New("failed to write to file"), err)
	}

	// 替换原文件
	if err := os.Rename(tmpFile, opts.DestPath); err != nil {
		os.Remove(tmpFile) // 删除临时文件
		return 0, errors.Join(errors.New("failed to rename temporary file"), err)
	}

	return written, nil
}

// GetFileMD5 获取文件的MD5校验和
// 参数:
//   - filePath: 文件路径
//
// 返回:
//   - MD5校验和
//   - 可能的错误
func GetFileMD5(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", errors.Join(errors.New("failed to open file for MD5 calculation"), err)
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", errors.Join(errors.New("failed to calculate MD5"), err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// GetRemoteFileSize 获取远程文件大小
// 参数:
//   - ctx: 上下文
//   - url: 文件URL
//   - timeout: 超时时间
//   - proxyURL: 代理服务器URL(可选)，支持http、https、socks5等格式
//
// 返回:
//   - 文件大小（字节）
//   - 可能的错误
func GetRemoteFileSize(ctx context.Context, url string, timeout time.Duration, proxyURL string) (int64, error) {
	// 创建resty客户端
	client := resty.New()

	// 设置超时
	client.SetTimeout(timeout)

	// 创建请求并设置上下文
	request := client.R().SetContext(ctx)

	// 如果有代理设置
	if proxyURL != "" {
		client.SetProxy(proxyURL)
	}

	// 发送HEAD请求
	resp, err := request.Head(url)
	if err != nil {
		return 0, errors.Join(errors.New("failed to get file info"), err)
	}

	if resp.StatusCode() != http.StatusOK {
		return 0, fmt.Errorf("failed to get file info, status code: %d", resp.StatusCode())
	}

	// 尝试从响应头获取Content-Length
	contentLength := resp.Header().Get("Content-Length")
	if contentLength == "" {
		return 0, errors.New("content-length header not found")
	}

	size, err := strconv.ParseInt(contentLength, 10, 64)
	if err != nil {
		return 0, errors.Join(errors.New("failed to parse content-length"), err)
	}

	return size, nil
}
