package github

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client клиент для работы с GitHub API
type Client struct {
	httpClient *http.Client
	token      string
}

func NewClient(token string) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		token: token,
	}
}

type GitHubFileResponse struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	SHA         string `json:"sha"`
	Size        int    `json:"size"`
	Content     string `json:"content"`
	Encoding    string `json:"encoding"`
	DownloadURL string `json:"download_url"`
}

type GitHubTreeItem struct {
	Path string `json:"path"`
	Type string `json:"type"` // "blob" or "tree"
	SHA  string `json:"sha"`
}

type GitHubTreeResponse struct {
	SHA  string           `json:"sha"`
	Tree []GitHubTreeItem `json:"tree"`
}

// GetFile получает содержимое файла из GitHub репозитория
func (c *Client) GetFile(owner, repo, path, branch string) (string, error) {
	if branch == "" {
		branch = "main"
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s",
		owner, repo, path, branch)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("ошибка создания запроса: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")
	if c.token != "" {
		req.Header.Set("Authorization", "token "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("GitHub API вернул статус %d: %s", resp.StatusCode, string(body))
	}

	var fileResp GitHubFileResponse
	if err := json.NewDecoder(resp.Body).Decode(&fileResp); err != nil {
		return "", fmt.Errorf("ошибка декодирования ответа: %w", err)
	}

	if fileResp.Encoding != "base64" {
		return "", fmt.Errorf("неподдерживаемая кодировка: %s", fileResp.Encoding)
	}

	decoded, err := base64.StdEncoding.DecodeString(fileResp.Content)
	if err != nil {
		return "", fmt.Errorf("ошибка декодирования base64: %w", err)
	}

	return string(decoded), nil
}

// FindDockerfiles ищет все Dockerfile в репозитории
func (c *Client) FindDockerfiles(owner, repo, branch string) ([]string, error) {
	if branch == "" {
		branch = "main"
	}

	// Получаем дерево файлов репозитория
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/git/trees/%s?recursive=1",
		owner, repo, branch)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания запроса: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")
	if c.token != "" {
		req.Header.Set("Authorization", "token "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API вернул статус %d: %s", resp.StatusCode, string(body))
	}

	var treeResp GitHubTreeResponse
	if err := json.NewDecoder(resp.Body).Decode(&treeResp); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа: %w", err)
	}

	// Фильтруем Dockerfile
	var dockerfiles []string
	for _, item := range treeResp.Tree {
		if item.Type == "blob" && c.isDockerfile(item.Path) {
			dockerfiles = append(dockerfiles, item.Path)
		}
	}

	return dockerfiles, nil
}

// isDockerfile проверяет, является ли файл Dockerfile
func (c *Client) isDockerfile(path string) bool {
	lowerPath := strings.ToLower(path)
	baseName := path[strings.LastIndex(path, "/")+1:]
	lowerBase := strings.ToLower(baseName)

	// Проверяем различные варианты имен Dockerfile
	return lowerBase == "dockerfile" ||
		strings.HasPrefix(lowerBase, "dockerfile.") ||
		strings.HasSuffix(lowerPath, ".dockerfile")
}
