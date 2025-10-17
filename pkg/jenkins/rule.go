package jenkins

// Rule интерфейс для правил анализа Jenkinsfile
type Rule interface {
	// Name возвращает имя правила
	Name() string

	// Description возвращает описание правила
	Description() string

	// Check проверяет Jenkinsfile и возвращает найденные нарушения
	Check(jenkinsfile *JenkinsfileContent) []Violation
}
