package cookies

import (
	"os"
	"path/filepath"

	"github.com/pkg/errors"
)

type Cookier interface {
	LoadCookies() ([]byte, error)
	SaveCookies(data []byte) error
	DeleteCookies() error
}

type localCookie struct {
	path string
}

func NewLoadCookie(path string) Cookier {
	if path == "" {
		panic("path is required")
	}

	return &localCookie{
		path: path,
	}
}

// LoadCookies 从文件中加载 cookies。
func (c *localCookie) LoadCookies() ([]byte, error) {

	data, err := os.ReadFile(c.path)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read cookies from tmp file")
	}

	return data, nil
}

// SaveCookies 保存 cookies 到文件中。
func (c *localCookie) SaveCookies(data []byte) error {
	return os.WriteFile(c.path, data, 0644)
}

// DeleteCookies 删除 cookies 文件。
func (c *localCookie) DeleteCookies() error {
	if _, err := os.Stat(c.path); os.IsNotExist(err) {
		// 文件不存在，返回 nil（认为已经删除）
		return nil
	}
	return os.Remove(c.path)
}

// GetCookiesFilePath 获取 cookies 文件路径。
// 支持多用户模式：通过 user_id 参数隔离存储
// 环境变量 COOKIES_DIR 可以指定 cookies 目录
func GetCookiesFilePath(userID ...string) string {
	cookiesDir := os.Getenv("COOKIES_DIR")
	if cookiesDir == "" {
		cookiesDir = "cookies" // 默认使用当前目录下的 cookies 文件夹
	}

	// 确保目录存在
	if err := os.MkdirAll(cookiesDir, 0755); err != nil {
		// 如果创建失败，使用旧路径
		cookiesDir = os.TempDir()
	}

	if len(userID) > 0 && userID[0] != "" {
		// 多用户模式：cookies/{user_id}.json
		return filepath.Join(cookiesDir, userID[0]+".json")
	}

	// 单用户/默认模式：cookies.json
	tmpDir := os.TempDir()
	oldPath := filepath.Join(tmpDir, "cookies.json")

	// 检查旧路径文件是否存在
	if _, err := os.Stat(oldPath); err == nil {
		// 文件存在，使用旧路径（向后兼容）
		return oldPath
	}

	// 使用新路径
	return filepath.Join(cookiesDir, "default.json")
}

// GetUserIDFromCookies 从 cookies 文件中提取用户标识
// 返回用户ID和错误
func GetUserIDFromCookies(cookiesData []byte) (string, error) {
	// 小红书 cookies 中通常包含 webid 或 userId
	// 这里简化处理，如果无法解析，返回空字符串
	return "", nil
}

// ListUsers 列出所有已登录的用户
func ListUsers() ([]string, error) {
	cookiesDir := os.Getenv("COOKIES_DIR")
	if cookiesDir == "" {
		cookiesDir = "cookies"
	}

	entries, err := os.ReadDir(cookiesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	var users []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if len(name) > 5 && name[len(name)-5:] == ".json" {
			userID := name[:len(name)-5]
			users = append(users, userID)
		}
	}

	return users, nil
}
