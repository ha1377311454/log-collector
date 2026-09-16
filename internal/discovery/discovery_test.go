package discovery

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"log-collector/internal/model"
)

func TestResolveProcessFileUsesTargetMountNamespace(t *testing.T) {
	procRoot := t.TempDir()
	openedPath := "/data/tingyun/logs/application.log"
	want := filepath.Join(procRoot, "123", "root", "data", "tingyun", "logs", "application.log")
	if err := os.MkdirAll(filepath.Dir(want), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(want, []byte("log"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, ok := resolveProcessFile(procRoot, 123, openedPath)
	if !ok || got != want {
		t.Fatalf("resolveProcessFile() = (%q, %v), want (%q, true)", got, ok, want)
	}
}

func TestExtractProcessDisplayNameUsesFirstMatchingRule(t *testing.T) {
	rules := []compiledProcessNameRule{
		{name: "spring", pattern: regexp.MustCompile(`(?:^|\s)-Dspring\.application\.name=([^\s]+)`)},
		{name: "jar", pattern: regexp.MustCompile(`(?:^|\s)-jar\s+(?:[^\s]*/)?([^/\s]+)\.jar(?:\s|$)`)},
	}
	cmdline := "java -Dspring.application.name=guanyun-auth -jar /app/fallback.jar"
	if got := extractProcessDisplayName(cmdline, rules, "java"); got != "guanyun-auth" {
		t.Fatalf("process display name = %q, want guanyun-auth", got)
	}
}

func TestExtractProcessDisplayNameFromExecutableJar(t *testing.T) {
	rules := []compiledProcessNameRule{
		{name: "jar", pattern: regexp.MustCompile(`(?:^|\s)-jar\s+(?:[^\s]*/)?([^/\s]+)\.jar(?:\s|$)`)},
	}
	if got := extractProcessDisplayName("java -jar /app/apm-dc-frontend.jar", rules, "java"); got != "apm-dc-frontend" {
		t.Fatalf("process display name = %q, want apm-dc-frontend", got)
	}
}

func TestExtractProcessDisplayNameFallsBackToComm(t *testing.T) {
	rules := []compiledProcessNameRule{{name: "spring", pattern: regexp.MustCompile(`-Dspring\.application\.name=([^\s]+)`)}}
	if got := extractProcessDisplayName("java com.example.Application", rules, "java"); got != "java" {
		t.Fatalf("process display name = %q, want java", got)
	}
}

func TestResolveProcessFileFallsBackToDirectPath(t *testing.T) {
	openedPath := filepath.Join(t.TempDir(), "application.log")
	if err := os.WriteFile(openedPath, []byte("log"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, ok := resolveProcessFile(t.TempDir(), 123, openedPath)
	if !ok || got != openedPath {
		t.Fatalf("resolveProcessFile() = (%q, %v), want (%q, true)", got, ok, openedPath)
	}
}

func TestPrepareResourceKeepsReportedProcessPath(t *testing.T) {
	target := model.FileTarget{
		Path:         "/proc/123/root/data/tingyun/logs/application.log",
		ReportedPath: "/data/tingyun/logs/application.log",
		SourceType:   "process",
		Rule:         "application",
	}

	prepareResource(&target)
	if got := target.ResourceAttributes["log.file.path"]; got != target.ReportedPath {
		t.Fatalf("log.file.path = %q, want %q", got, target.ReportedPath)
	}
}
