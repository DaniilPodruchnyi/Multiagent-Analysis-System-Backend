package dockerfile

// Rule интерфейс для правил анализа Dockerfile
type Rule interface {
	// Name возвращает имя правила
	Name() string

	// Description возвращает описание правила
	Description() string

	// Check проверяет Dockerfile и возвращает найденные нарушения
	Check(dockerfile *DockerfileContent) []Violation
}
