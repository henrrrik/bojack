package runway

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// CommandExecutor runs a CLI command and returns its stdout.
type CommandExecutor interface {
	Execute(ctx context.Context, args ...string) ([]byte, error)
}

// Runner provides typed access to Runway CLI commands.
type Runner interface {
	CLIInfo(ctx context.Context) (CLIInfo, error)
	AppList(ctx context.Context) ([]AppListEntry, error)
	AppShow(ctx context.Context, appName string) (*AppDetail, error)
	AppProcesses(ctx context.Context, appName string) ([]Process, error)
	AppStats(ctx context.Context, appName, interval string) (Stats, error)
	AppConfig(ctx context.Context, appName string) (AppConfig, error)
	AppDomains(ctx context.Context, appName string) ([]Domain, error)
	AppShares(ctx context.Context, appName string) (*AppShareList, error)
	AppLogs(ctx context.Context, appName string, opts LogOptions) ([]LogEntry, error)
	AppOpen(ctx context.Context, appName string) error
	AppRestart(ctx context.Context, appName string) error
	ServiceRestart(ctx context.Context, name string) error
	ServiceBackupCreate(ctx context.Context, name string) error
	DomainVerify(ctx context.Context, domain string) error
	AppConfigSet(ctx context.Context, appName, assignment string) error
	AppConfigRm(ctx context.Context, appName, key string) error
	ServiceConfigSet(ctx context.Context, name, assignment string) error
	ServiceConfigRm(ctx context.Context, name, key string) error
	AppPlanSet(ctx context.Context, appName, plan string) error
	VolumeSet(ctx context.Context, name string, sizeMiB int) error
	ServiceList(ctx context.Context) ([]Service, error)
	ServiceShow(ctx context.Context, name string) (*Service, error)
	ServiceDSN(ctx context.Context, name string) (ServiceDSN, error)
	ServiceStats(ctx context.Context, name, interval string) (Stats, error)
	ServiceConfig(ctx context.Context, name string) (ServiceConfig, error)
	ServiceBackups(ctx context.Context, name string) (json.RawMessage, error)
	VolumeList(ctx context.Context) ([]Volume, error)
	DomainList(ctx context.Context) ([]RootDomain, error)
	PolicyList(ctx context.Context) ([]Policy, error)
	RegionList(ctx context.Context) ([]Region, error)
	PlanList(ctx context.Context) ([]Plan, error)
	TemplateList(ctx context.Context) ([]Template, error)
	TemplateShow(ctx context.Context, name string) (*Template, error)
	VolumeShow(ctx context.Context, name string) (*Volume, error)
	RegistryList(ctx context.Context) ([]Registry, error)
	SSHKeyList(ctx context.Context) ([]SSHKey, error)
	APIKeyList(ctx context.Context) ([]APIKey, error)
}

// CLIInfo identifies the runway CLI that commands are run with.
type CLIInfo struct {
	Version string
	Path    string // where the binary was found, or "" if unknown
}

// BinaryLocator is implemented by executors that can say which binary they
// run.
type BinaryLocator interface {
	BinaryPath() (string, error)
}

// BinaryPath finds the binary on PATH, as running a command would.
func (e *ExecCommandExecutor) BinaryPath() (string, error) {
	return exec.LookPath(e.binary)
}

// IsNotLoggedIn reports whether err is the CLI refusing a command because
// no one is logged in ("Unauthorized: Please login first").
func IsNotLoggedIn(err error) bool {
	var cliErr *CLIError
	if !errors.As(err, &cliErr) {
		return false
	}
	m := strings.ToLower(cliErr.Message)
	return strings.Contains(m, "unauthorized") || strings.Contains(m, "please login")
}

// IsNotInstalled reports whether err is the runway binary not being found.
func IsNotInstalled(err error) bool {
	return errors.Is(err, exec.ErrNotFound)
}

// cliVersion is the output of "version -o json".
type cliVersion struct {
	Version string `json:"version"`
}

// CLIInfo reports the CLI's version and where its binary is. If the binary
// cannot be found, no command is run.
func (r *CLIRunner) CLIInfo(ctx context.Context) (CLIInfo, error) {
	var info CLIInfo
	if loc, ok := r.exec.(BinaryLocator); ok {
		path, err := loc.BinaryPath()
		if err != nil {
			return info, err
		}
		info.Path = path
	}
	v, err := runJSON[cliVersion](ctx, r.exec, "version", "-o", "json")
	info.Version = v.Version
	return info, err
}

// ExecCommandExecutor implements CommandExecutor using os/exec.
type ExecCommandExecutor struct {
	binary string
}

// NewExecCommandExecutor creates an executor that calls the given binary.
func NewExecCommandExecutor(binary string) *ExecCommandExecutor {
	return &ExecCommandExecutor{binary: binary}
}

// Execute runs the binary and returns its stdout. If it fails, the error
// carries the CLI's own explanation (see cliErrorMessage) when there is one.
func (e *ExecCommandExecutor) Execute(ctx context.Context, args ...string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, e.binary, args...).Output()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if msg := cliErrorMessage(out, exitErr.Stderr); msg != "" {
			return out, &CLIError{Message: msg, Err: err}
		}
	}
	return out, err
}

// CLIError is a failed CLI command with the CLI's explanation.
type CLIError struct {
	Message string
	Err     error
}

func (e *CLIError) Error() string { return e.Message }
func (e *CLIError) Unwrap() error { return e.Err }

// cliErrorMessage extracts the CLI's error message from a failed command's
// output. With -o json the CLI prints {"error": "..."} on stdout; otherwise
// it prints a boxed message on stdout, with log lines ("level=...") on
// stderr. Returns "" if there is no message.
func cliErrorMessage(stdout, stderr []byte) string {
	var j struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(stdout, &j) == nil && j.Error != "" {
		return j.Error
	}
	var lines []string
	for _, l := range strings.Split(string(stdout)+"\n"+string(stderr), "\n") {
		l = strings.Trim(l, " \t─│╭╮╰╯")
		if l == "" || strings.HasPrefix(l, "level=") || strings.HasPrefix(l, "ERROR running ") {
			continue
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "; ")
}

// CLIRunner implements Runner by shelling out to the runway CLI.
type CLIRunner struct {
	exec CommandExecutor
	now  func() time.Time
}

// NewCLIRunner creates a Runner backed by the given CommandExecutor.
func NewCLIRunner(exec CommandExecutor) *CLIRunner {
	return &CLIRunner{exec: exec, now: time.Now}
}

// WithClock replaces the clock used to compute relative log start times.
func (r *CLIRunner) WithClock(now func() time.Time) *CLIRunner {
	r.now = now
	return r
}

func (r *CLIRunner) AppList(ctx context.Context) ([]AppListEntry, error) {
	return runJSON[[]AppListEntry](ctx, r.exec, "app", "ls", "-o", "json")
}

func (r *CLIRunner) AppShow(ctx context.Context, appName string) (*AppDetail, error) {
	return runJSONPtr[AppDetail](ctx, r.exec, "app", "show", "-a", appName, "-o", "json")
}

func (r *CLIRunner) AppProcesses(ctx context.Context, appName string) ([]Process, error) {
	return runJSON[[]Process](ctx, r.exec, "app", "ps", "-a", appName, "-o", "json")
}

// AppStats fetches app metrics over interval (a Go duration such as "24h").
func (r *CLIRunner) AppStats(ctx context.Context, appName, interval string) (Stats, error) {
	return runJSON[Stats](ctx, r.exec, "app", "stats", "-a", appName, "-i", interval, "-o", "json")
}

func (r *CLIRunner) AppConfig(ctx context.Context, appName string) (AppConfig, error) {
	return runJSON[AppConfig](ctx, r.exec, "app", "config", "ls", "-a", appName, "-o", "json")
}

func (r *CLIRunner) AppDomains(ctx context.Context, appName string) ([]Domain, error) {
	return runJSON[[]Domain](ctx, r.exec, "app", "domain", "ls", "-a", appName, "-o", "json")
}

func (r *CLIRunner) AppShares(ctx context.Context, appName string) (*AppShareList, error) {
	return runJSONPtr[AppShareList](ctx, r.exec, "app", "share", "ls", "-a", appName, "-o", "json")
}

// logTimeLayout is the only --start/--end format the CLI accepts. It has no
// zone; the CLI reads it in local time, which r.now() also returns.
const logTimeLayout = "2006-01-02T15:04:05"

// runtimeLogType is the LogEntry.Type of an app's runtime logs.
const runtimeLogType = "app"

// AppLogs fetches app logs selected by opts.
//
// The CLI's --no-runtime flag also drops system logs (runway CLI 1.49.0), so
// runtime entries are filtered here instead. As a result, with NoRuntime the
// limit counts lines before filtering.
func (r *CLIRunner) AppLogs(ctx context.Context, appName string, opts LogOptions) ([]LogEntry, error) {
	args := []string{"app", "logs", "-a", appName}
	if opts.NoBuild {
		args = append(args, "--no-build")
	}
	if opts.NoSystem {
		args = append(args, "--no-system")
	}
	if opts.Since > 0 {
		args = append(args, "--start", r.now().Add(-opts.Since).Format(logTimeLayout))
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = DefaultLogLimit
	}
	args = append(args, "--limit", strconv.Itoa(limit), "-o", "json")
	logs, err := runJSON[[]LogEntry](ctx, r.exec, args...)
	if err != nil || !opts.NoRuntime {
		return logs, err
	}
	return withoutType(logs, runtimeLogType), nil
}

func withoutType(logs []LogEntry, typ string) []LogEntry {
	kept := logs[:0:0]
	for _, l := range logs {
		if l.Type != typ {
			kept = append(kept, l)
		}
	}
	return kept
}

func (r *CLIRunner) AppOpen(ctx context.Context, appName string) error {
	_, err := r.exec.Execute(ctx, "app", "open", "-a", appName)
	return err
}

// AppRestart restarts an app. -y keeps the CLI from prompting.
func (r *CLIRunner) AppRestart(ctx context.Context, appName string) error {
	_, err := r.exec.Execute(ctx, "app", "restart", "-a", appName, "-y")
	return err
}

// ServiceRestart restarts a service. -y keeps the CLI from prompting.
func (r *CLIRunner) ServiceRestart(ctx context.Context, name string) error {
	_, err := r.exec.Execute(ctx, "service", "restart", name, "-y")
	return err
}

// ServiceBackupCreate starts a backup of a service.
func (r *CLIRunner) ServiceBackupCreate(ctx context.Context, name string) error {
	_, err := r.exec.Execute(ctx, "service", "backup", "create", name, "-y")
	return err
}

// DomainVerify re-runs the verification check of a root domain.
func (r *CLIRunner) DomainVerify(ctx context.Context, domain string) error {
	_, err := r.exec.Execute(ctx, "domain", "verify", domain, "-y")
	return err
}

// AppConfigSet sets one config value; assignment is KEY=value.
func (r *CLIRunner) AppConfigSet(ctx context.Context, appName, assignment string) error {
	_, err := r.exec.Execute(ctx, "app", "config", "set", "-a", appName, assignment, "-y")
	return hideAssignedValue(err, assignment)
}

// hideAssignedValue removes the value of a KEY=value assignment from err's
// message: the CLI may echo a failed assignment back, and the value can be a
// secret. The original error is not wrapped, so it can't be printed later.
func hideAssignedValue(err error, assignment string) error {
	_, value, _ := strings.Cut(assignment, "=")
	if err == nil || value == "" || !strings.Contains(err.Error(), value) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), value, "********"))
}

// AppConfigRm removes one config value.
func (r *CLIRunner) AppConfigRm(ctx context.Context, appName, key string) error {
	_, err := r.exec.Execute(ctx, "app", "config", "rm", "-a", appName, key, "-y")
	return err
}

// ServiceConfigSet sets one service config value; assignment is KEY=value.
func (r *CLIRunner) ServiceConfigSet(ctx context.Context, name, assignment string) error {
	_, err := r.exec.Execute(ctx, "service", "config", "set", name, assignment, "-y")
	return hideAssignedValue(err, assignment)
}

// ServiceConfigRm removes one service config value.
func (r *CLIRunner) ServiceConfigRm(ctx context.Context, name, key string) error {
	_, err := r.exec.Execute(ctx, "service", "config", "rm", name, key, "-y")
	return err
}

// AppPlanSet moves an app to another plan.
func (r *CLIRunner) AppPlanSet(ctx context.Context, appName, plan string) error {
	_, err := r.exec.Execute(ctx, "app", "plan", "set", "-a", appName, "-p", plan, "-y")
	return err
}

// VolumeSet grows a volume to sizeMiB. Volumes cannot shrink.
func (r *CLIRunner) VolumeSet(ctx context.Context, name string, sizeMiB int) error {
	_, err := r.exec.Execute(ctx, "volume", "set", name, strconv.Itoa(sizeMiB), "-y")
	return err
}

func (r *CLIRunner) ServiceList(ctx context.Context) ([]Service, error) {
	return runJSON[[]Service](ctx, r.exec, "service", "ls", "-o", "json")
}

func (r *CLIRunner) ServiceShow(ctx context.Context, name string) (*Service, error) {
	return runJSONPtr[Service](ctx, r.exec, "service", "show", name, "-o", "json")
}

func (r *CLIRunner) ServiceDSN(ctx context.Context, name string) (ServiceDSN, error) {
	return runJSON[ServiceDSN](ctx, r.exec, "service", "dsn", name, "-o", "json")
}

// ServiceStats fetches service metrics over interval (a Go duration such as "24h").
func (r *CLIRunner) ServiceStats(ctx context.Context, name, interval string) (Stats, error) {
	return runJSON[Stats](ctx, r.exec, "service", "stats", name, "-i", interval, "-o", "json")
}

func (r *CLIRunner) ServiceConfig(ctx context.Context, name string) (ServiceConfig, error) {
	return runJSON[ServiceConfig](ctx, r.exec, "service", "config", "ls", name, "-o", "json")
}

func (r *CLIRunner) ServiceBackups(ctx context.Context, name string) (json.RawMessage, error) {
	out, err := r.exec.Execute(ctx, "service", "backup", "ls", name, "-o", "json")
	if err != nil {
		return nil, err
	}
	return json.RawMessage(out), nil
}

func (r *CLIRunner) VolumeList(ctx context.Context) ([]Volume, error) {
	return runJSON[[]Volume](ctx, r.exec, "volume", "ls", "-o", "json")
}

func (r *CLIRunner) DomainList(ctx context.Context) ([]RootDomain, error) {
	return runJSON[[]RootDomain](ctx, r.exec, "domain", "ls", "-o", "json")
}

func (r *CLIRunner) PolicyList(ctx context.Context) ([]Policy, error) {
	return runJSON[[]Policy](ctx, r.exec, "policy", "ls", "-o", "json")
}

func (r *CLIRunner) RegionList(ctx context.Context) ([]Region, error) {
	return runJSON[[]Region](ctx, r.exec, "region", "ls", "-o", "json")
}

func (r *CLIRunner) PlanList(ctx context.Context) ([]Plan, error) {
	return runJSON[[]Plan](ctx, r.exec, "plan", "ls", "-o", "json")
}

func (r *CLIRunner) TemplateList(ctx context.Context) ([]Template, error) {
	return runJSON[[]Template](ctx, r.exec, "template", "ls", "-o", "json")
}

func (r *CLIRunner) TemplateShow(ctx context.Context, name string) (*Template, error) {
	return runJSONPtr[Template](ctx, r.exec, "template", "show", name, "-o", "json")
}

func (r *CLIRunner) VolumeShow(ctx context.Context, name string) (*Volume, error) {
	return runJSONPtr[Volume](ctx, r.exec, "volume", "show", name, "-o", "json")
}

func (r *CLIRunner) RegistryList(ctx context.Context) ([]Registry, error) {
	return runJSON[[]Registry](ctx, r.exec, "registry", "ls", "-o", "json")
}

func (r *CLIRunner) SSHKeyList(ctx context.Context) ([]SSHKey, error) {
	return runJSON[[]SSHKey](ctx, r.exec, "key", "ls", "-o", "json")
}

func (r *CLIRunner) APIKeyList(ctx context.Context) ([]APIKey, error) {
	return runJSON[[]APIKey](ctx, r.exec, "api-key", "ls", "-o", "json")
}

func runJSON[T any](ctx context.Context, exec CommandExecutor, args ...string) (T, error) {
	var result T
	out, err := exec.Execute(ctx, args...)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(out, &result)
	return result, err
}

func runJSONPtr[T any](ctx context.Context, exec CommandExecutor, args ...string) (*T, error) {
	out, err := exec.Execute(ctx, args...)
	if err != nil {
		return nil, err
	}
	var result T
	err = json.Unmarshal(out, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
