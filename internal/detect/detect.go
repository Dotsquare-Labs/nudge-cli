package detect

import "os"

// Metadata gathers environment metadata: hostname, CI provider, and
// any extra CI-specific context (repo name, run ID, etc.).
func Metadata() map[string]string {
	m := make(map[string]string)

	if host, err := os.Hostname(); err == nil && host != "" {
		m["host"] = host
	}

	detectCI(m)

	return m
}

func detectCI(m map[string]string) {
	switch {
	case os.Getenv("GITHUB_ACTIONS") == "true":
		m["ci"] = "github-actions"
		setIfPresent(m, "ci_repo", "GITHUB_REPOSITORY")
		setIfPresent(m, "ci_run", "GITHUB_RUN_ID")

	case os.Getenv("GITLAB_CI") == "true":
		m["ci"] = "gitlab-ci"
		setIfPresent(m, "ci_repo", "CI_PROJECT_PATH")
		setIfPresent(m, "ci_run", "CI_PIPELINE_ID")

	case os.Getenv("CIRCLECI") == "true":
		m["ci"] = "circleci"
		setIfPresent(m, "ci_repo", "CIRCLE_PROJECT_REPONAME")
		setIfPresent(m, "ci_run", "CIRCLE_BUILD_NUM")

	case os.Getenv("CI") != "":
		m["ci"] = "ci"
	}
}

func setIfPresent(m map[string]string, key, envVar string) {
	if v := os.Getenv(envVar); v != "" {
		m[key] = v
	}
}
