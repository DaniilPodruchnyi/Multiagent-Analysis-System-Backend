package github

import (
	"fmt"
	"strings"
)

// Repository представляет GitHub репозиторий
type Repository struct {
	Owner  string
	Name   string
	Branch string
}

// ParseRepoURL парсит URL GitHub репозитория
// Поддерживаемые форматы:
// - https://github.com/owner/repo
// - https://github.com/owner/repo/tree/branch
// - owner/repo
func ParseRepoURL(url string) (*Repository, error) {
	url = strings.TrimSpace(url)
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimPrefix(url, "github.com/")
	url = strings.TrimSuffix(url, "/")

	parts := strings.Split(url, "/")

	if len(parts) < 2 {
		return nil, fmt.Errorf("неверный формат URL репозитория: %s", url)
	}

	repo := &Repository{
		Owner:  parts[0],
		Name:   parts[1],
		Branch: "main", // default
	}

	// Проверяем, указана ли ветка
	if len(parts) >= 4 && parts[2] == "tree" {
		repo.Branch = parts[3]
	}

	return repo, nil
}

// GetDockerfile получает содержимое Dockerfile из репозитория
func (r *Repository) GetDockerfile(client *Client, path string) (string, error) {
	if path == "" {
		path = "Dockerfile"
	}

	return client.GetFile(r.Owner, r.Name, path, r.Branch)
}

// String возвращает строковое представление репозитория
func (r *Repository) String() string {
	return fmt.Sprintf("%s/%s@%s", r.Owner, r.Name, r.Branch)
}
