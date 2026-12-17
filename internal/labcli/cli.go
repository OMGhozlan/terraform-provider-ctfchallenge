// Package labcli runs the companion CTF workflow using the local Terraform CLI.
package labcli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/omghozlan/terraform-provider-ctfchallenge/internal/lab"
	"github.com/omghozlan/terraform-provider-ctfchallenge/internal/labsource"
	"github.com/omghozlan/terraform-provider-ctfchallenge/internal/version"
)

const progressFile = ".ctf-progress.json"

func Run(args []string) int {
	if err := run(args); err != nil {
		fmt.Fprintln(os.Stderr, "CTF:", err)
		return 1
	}
	return 0
}
func usage() {
	fmt.Println("Atlas Terraform CTF\n  ctf version\n  ctf list\n  ctf info <01..18>\n  ctf hint <01..18> [1|2]\n  ctf init [--upgrade]\n  ctf grade <01..18>\n  ctf progress\nRun init/grade/progress from the lab root. This is a local learning tool, not a secure scoring service.")
}
func run(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		usage()
		return nil
	}
	switch args[0] {
	case "version":
		if len(args) != 1 {
			return fmt.Errorf("usage: ctf version")
		}
		fmt.Println(version.Current())
		return nil
	case "list":
		if len(args) != 1 {
			return fmt.Errorf("usage: ctf list")
		}
		total := 0
		for _, m := range lab.Catalog() {
			fmt.Printf("%s  %-42s %3d pts  [%s]\n", m.ID, m.Title, m.Points, m.Mode)
			total += m.Points
		}
		fmt.Printf("Total: %d points\n", total)
		return nil
	case "info", "hint", "grade":
		if len(args) < 2 || len(args) > 3 || (args[0] != "hint" && len(args) != 2) {
			return fmt.Errorf("usage: ctf %s <mission ID>", args[0])
		}
		id := args[1]
		if n, err := strconv.Atoi(id); err == nil {
			id = fmt.Sprintf("%02d", n)
		}
		m, err := lab.Find(id)
		if err != nil {
			return err
		}
		switch args[0] {
		case "info":
			fmt.Printf("%s - %s (%d points; %s)\n%s\n", m.ID, m.Title, m.Points, m.Mode, m.Goal)
			if len(m.Prerequisites) > 0 {
				fmt.Printf("Recommended prerequisite: %s\n", strings.Join(m.Prerequisites, ", "))
			}
			for i, t := range m.Tasks {
				fmt.Printf("%d. %s\n", i+1, t)
			}
			fmt.Printf("Topics: %s\n", strings.Join(m.Topics, ", "))
			return nil
		case "hint":
			level := 1
			if len(args) == 3 {
				level, err = strconv.Atoi(args[2])
				if err != nil {
					return fmt.Errorf("hint level must be 1 or 2")
				}
			}
			if level < 1 || level > len(m.Hints) {
				return fmt.Errorf("hint level must be 1 or 2")
			}
			fmt.Println(m.Hints[level-1])
			return nil
		case "grade":
			return grade(m)
		}
	case "init":
		if len(args) > 2 || (len(args) == 2 && args[1] != "--upgrade") {
			return fmt.Errorf("usage: ctf init [--upgrade]")
		}
		return initialize(len(args) == 2)
	case "progress":
		if len(args) != 1 {
			return fmt.Errorf("usage: ctf progress")
		}
		p, err := loadProgress()
		if err != nil {
			return err
		}
		score, max := 0, 0
		for _, m := range lab.Catalog() {
			max += m.Points
			status := "[ ]"
			if p.Completed[m.ID] {
				status = "[x]"
				score += m.Points
			}
			fmt.Printf("%s %s %s\n", status, m.ID, m.Title)
		}
		fmt.Printf("Score: %d / %d (local, non-authoritative)\n", score, max)
		return nil
	}
	usage()
	return fmt.Errorf("unknown command %q", args[0])
}

// Avoid inherited CLI arguments silently changing the assessment, e.g. -target.
// Preserve TF_VAR_* and normal environment; learners are instructed to use baseline defaults.
func terraform(args ...string) ([]byte, []byte, int, error) {
	binary, err := exec.LookPath("terraform")
	if err != nil {
		return nil, nil, -1, fmt.Errorf("terraform not found in PATH")
	}
	cmd := exec.Command(binary, args...)
	for _, v := range os.Environ() {
		k := strings.SplitN(v, "=", 2)[0]
		if k == "TF_CLI_ARGS" || strings.HasPrefix(k, "TF_CLI_ARGS_") || k == "TF_LOG" || strings.HasPrefix(k, "TF_LOG_") {
			continue
		}
		cmd.Env = append(cmd.Env, v)
	}
	cmd.Env = append(cmd.Env, "TF_IN_AUTOMATION=1")
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err = cmd.Run()
	if err == nil {
		return out.Bytes(), stderr.Bytes(), 0, nil
	}
	if exit, ok := err.(*exec.ExitError); ok {
		return out.Bytes(), stderr.Bytes(), exit.ExitCode(), nil
	}
	return out.Bytes(), stderr.Bytes(), -1, err
}
func execute(args ...string) error {
	out, stderr, code, err := terraform(args...)
	if err != nil {
		return err
	}
	fmt.Print(string(out))
	fmt.Fprint(os.Stderr, string(stderr))
	if code != 0 {
		return fmt.Errorf("terraform %s exited %d", args[0], code)
	}
	return nil
}
func initialize(upgrade bool) error {
	providerVersion := version.Current()
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if _, err = os.Stat(filepath.Join(cwd, "versions.tf")); err != nil {
		return fmt.Errorf("run ctf init from the lab root containing versions.tf")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	self, err = filepath.EvalSymlinks(self)
	if err != nil {
		return err
	}
	mirror := filepath.Join(cwd, ".ctf-mirror")
	initArgs := []string{"init", "-input=false", "-no-color", "-plugin-dir=" + mirror}
	if upgrade {
		initArgs = append(initArgs, "-upgrade")
	}
	finish := func() error {
		if err := execute(initArgs...); err != nil {
			return err
		}
		return checkProviderVersion()
	}
	dest := filepath.Join(mirror, "registry.terraform.io", "omghozlan", "ctfchallenge", providerVersion, runtime.GOOS+"_"+runtime.GOARCH)
	if err = os.MkdirAll(dest, 0700); err != nil {
		return err
	}
	name := "terraform-provider-ctfchallenge_v" + providerVersion
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	target := filepath.Join(dest, name)
	// Reinitializing after adding a local module should not rewrite a running
	// provider or disturb the package checksum when the binary has not changed.
	if sameContent(self, target) {
		return finish()
	}
	src, err := os.Open(self)
	if err != nil {
		return err
	}
	defer src.Close()
	tmp, err := os.CreateTemp(dest, ".provider-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = io.Copy(tmp, src); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Chmod(0700); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), target); err != nil {
		return err
	}
	return finish()
}
func sameContent(a, b string) bool {
	hash := func(path string) ([]byte, error) {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		h := sha256.New()
		if _, err = io.Copy(h, f); err != nil {
			return nil, err
		}
		return h.Sum(nil), nil
	}
	x, err := hash(a)
	if err != nil {
		return false
	}
	y, err := hash(b)
	return err == nil && bytes.Equal(x, y)
}

// Compare the selected provider with the companion before grading; do not silently
// mix a newer grader and an older provider package.
func checkProviderVersion() error {
	out, stderr, code, err := terraform("version", "-json")
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("terraform version failed (%d): %s", code, strings.TrimSpace(string(stderr)))
	}
	return checkVersionJSON(out, version.Current())
}

func getDocument(args ...string) (lab.Document, error) {
	out, stderr, code, err := terraform(args...)
	if err != nil {
		return lab.Document{}, err
	}
	if code != 0 {
		return lab.Document{}, fmt.Errorf("terraform %s failed (%d): %s", args[0], code, strings.TrimSpace(string(stderr)))
	}
	return lab.ParseDocument(out)
}
func plan(dir, name string, args ...string) (lab.ProbeResult, int, error) {
	path := filepath.Join(dir, name+".tfplan")
	cmd := append([]string{"plan", "-input=false", "-no-color", "-detailed-exitcode", "-out=" + path}, args...)
	out, stderr, code, err := terraform(cmd...)
	r := lab.ProbeResult{Failed: code != 0 && code != 2, Diagnostic: string(out) + "\n" + string(stderr)}
	if err != nil {
		return r, code, err
	}
	if r.Failed {
		return r, code, nil
	}
	doc, err := getDocument("show", "-json", path)
	r.Document = doc
	return r, code, err
}
func grade(m lab.Mission) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	source, err := labsource.Load(cwd)
	if err != nil {
		return err
	}
	if !lab.FindBlock(source.Root, "terraform").Exists() {
		return fmt.Errorf("run grade from the lab root")
	}
	if err = checkProviderVersion(); err != nil {
		return err
	}
	fmt.Printf("Mission %s - %s\n", m.ID, m.Title)
	if err = execute("validate", "-no-color"); err != nil {
		return err
	}
	// terraform show -json on an empty state may return no format_version. All missions require an applied predecessor or an applied resource.
	state, err := getDocument("show", "-json")
	if err != nil {
		return fmt.Errorf("read applied state (apply the baseline first): %w", err)
	}
	temp, err := os.MkdirTemp("", "atlas-ctf-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	baseline, code, err := plan(temp, "baseline")
	if err != nil {
		return err
	}
	if baseline.Failed {
		return fmt.Errorf("baseline plan failed:\n%s", baseline.Diagnostic)
	}
	if m.Mode == "applied" && code != 0 {
		return fmt.Errorf("baseline has unapplied changes; review terraform plan, apply, then grade")
	}
	e := lab.Evidence{Source: source, State: state.Values, Plan: baseline.Document, Probes: map[string]lab.ProbeResult{}}
	for _, probe := range lab.Probes(m.ID) {
		fmt.Printf("Planning probe: %s (not applying)\n", probe.Name)
		p, _, err := plan(temp, probe.Name, probe.Args...)
		if err != nil {
			return err
		}
		if p.Failed && !probe.ExpectError {
			return fmt.Errorf("probe %s failed unexpectedly:\n%s", probe.Name, p.Diagnostic)
		}
		e.Probes[probe.Name] = p
	}
	if m.ID == "15" {
		// The grader runs plan-only tests. Refuse an unintentional apply even if
		// a learner omitted command (Terraform defaults test runs to apply).
		runs := 0
		for _, b := range source.Tests {
			if b.Type == "run" {
				runs++
				if !b.Attr("command").Ref("plan") {
					return fmt.Errorf("all runs in tests/platform.tftest.hcl must explicitly use command = plan")
				}
			}
		}
		if runs == 0 {
			return fmt.Errorf("create tests/platform.tftest.hcl with the required plan runs")
		}
		fmt.Println("Running native Terraform tests in their isolated test state...")
		out, stderr, code, err := terraform("test", "-no-color", "-filter=tests/platform.tftest.hcl")
		if err != nil {
			return err
		}
		fmt.Print(string(out))
		fmt.Fprint(os.Stderr, string(stderr))
		e.TestsPassed = code == 0
	}
	result := lab.Grade(m.ID, e)
	for _, c := range result.Checks {
		status := "FAIL"
		if c.Passed {
			status = "PASS"
		}
		fmt.Printf("[%s] %s\n", status, c.Message)
	}
	if !result.Passed() {
		return fmt.Errorf("mission not yet complete; review the failed checks and ctf hint %s", m.ID)
	}
	p, err := loadProgress()
	if err != nil {
		return err
	}
	already := p.Completed[m.ID]
	p.Completed[m.ID] = true
	if err = saveProgress(p); err != nil {
		return fmt.Errorf("mission passed but progress could not be saved: %w", err)
	}
	fmt.Printf("\n%s\n", m.Flag())
	if already {
		fmt.Printf("Already earned %d points (not counted again).\n", m.Points)
	} else {
		fmt.Printf("Earned %d points.\n", m.Points)
	}
	if m.Mode == "transition" {
		fmt.Println("Plan evidence passed. Review terraform plan and apply the transition yourself.")
	}
	return nil
}

type progress struct {
	Completed map[string]bool `json:"completed"`
}

func loadProgress() (progress, error) {
	p := progress{Completed: map[string]bool{}}
	b, err := os.ReadFile(progressFile)
	if os.IsNotExist(err) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	if err = json.Unmarshal(b, &p); err != nil {
		return p, err
	}
	if p.Completed == nil {
		p.Completed = map[string]bool{}
	}
	return p, nil
}
func saveProgress(p progress) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(".", ".ctf-progress-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), progressFile)
}
