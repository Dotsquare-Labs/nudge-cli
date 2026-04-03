package detect

import "testing"

func TestMetadata_Hostname(t *testing.T) {
	m := Metadata()
	if m["host"] == "" {
		t.Error("expected non-empty hostname")
	}
}

func TestMetadata_GitHubActions(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_REPOSITORY", "org/repo")
	t.Setenv("GITHUB_RUN_ID", "12345")
	// Clear other CI vars.
	t.Setenv("GITLAB_CI", "")
	t.Setenv("CIRCLECI", "")
	t.Setenv("CI", "")

	m := Metadata()
	if m["ci"] != "github-actions" {
		t.Errorf("ci = %q, want %q", m["ci"], "github-actions")
	}
	if m["ci_repo"] != "org/repo" {
		t.Errorf("ci_repo = %q, want %q", m["ci_repo"], "org/repo")
	}
	if m["ci_run"] != "12345" {
		t.Errorf("ci_run = %q, want %q", m["ci_run"], "12345")
	}
}

func TestMetadata_GitLabCI(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "")
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("CI_PROJECT_PATH", "group/project")
	t.Setenv("CI_PIPELINE_ID", "999")
	t.Setenv("CIRCLECI", "")
	t.Setenv("CI", "")

	m := Metadata()
	if m["ci"] != "gitlab-ci" {
		t.Errorf("ci = %q, want %q", m["ci"], "gitlab-ci")
	}
	if m["ci_repo"] != "group/project" {
		t.Errorf("ci_repo = %q, want %q", m["ci_repo"], "group/project")
	}
}

func TestMetadata_CircleCI(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "")
	t.Setenv("GITLAB_CI", "")
	t.Setenv("CIRCLECI", "true")
	t.Setenv("CIRCLE_PROJECT_REPONAME", "myrepo")
	t.Setenv("CIRCLE_BUILD_NUM", "77")
	t.Setenv("CI", "")

	m := Metadata()
	if m["ci"] != "circleci" {
		t.Errorf("ci = %q, want %q", m["ci"], "circleci")
	}
	if m["ci_repo"] != "myrepo" {
		t.Errorf("ci_repo = %q, want %q", m["ci_repo"], "myrepo")
	}
}

func TestMetadata_GenericCI(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "")
	t.Setenv("GITLAB_CI", "")
	t.Setenv("CIRCLECI", "")
	t.Setenv("CI", "true")

	m := Metadata()
	if m["ci"] != "ci" {
		t.Errorf("ci = %q, want %q", m["ci"], "ci")
	}
}

func TestMetadata_NoCI(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "")
	t.Setenv("GITLAB_CI", "")
	t.Setenv("CIRCLECI", "")
	t.Setenv("CI", "")

	m := Metadata()
	if _, ok := m["ci"]; ok {
		t.Errorf("expected no ci key, got %q", m["ci"])
	}
}
