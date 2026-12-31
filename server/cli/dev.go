package cli

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
)

const (
	defaultDevPort      = "8680"
	defaultDevWebPort   = "5173"
	devCodegenDebounce  = 300 * time.Millisecond
	devProcessStopGrace = 2 * time.Second
)

const devHelpText = `usage: octarq dev [--dir <app>] [--port <backend-port>] [--web-port <vite-port>]

Run a standalone octarq app with Air, the Vite dev server, and typed API regeneration.

Flags:
  --dir <app>         App directory (default: .)
  --port <port>       Backend port (default: OCTARQ_PORT or 8680)
  --web-port <port>   Vite dev server port (default: 5173)

Requirements:
  octarq.yaml in the app directory
  air on PATH or in $(go env GOPATH)/bin
  pnpm on PATH
The backend port and web port must differ. Press Ctrl+C to stop.
`

type devRuntime struct {
	lookPath func(string) (string, error)
	gopath   func() (string, error)
	signals  <-chan os.Signal
	codegen  func(args []string, stdout, stderr io.Writer) int
}

func RunDev(args []string, stdout, stderr io.Writer) int {
	signalCh := make(chan os.Signal, 2)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signalCh)
	return runDev(args, stdout, stderr, devRuntime{
		lookPath: exec.LookPath,
		gopath:   goEnvGOPATH,
		signals:  signalCh,
		codegen:  RunCodegen,
	})
}

func goEnvGOPATH() (string, error) {
	out, err := exec.Command("go", "env", "GOPATH").Output()
	if err != nil {
		return "", err
	}
	value := strings.TrimSpace(string(out))
	if value == "" {
		return "", errors.New("go env GOPATH returned an empty path")
	}
	return value, nil
}

func runDev(args []string, stdout, stderr io.Writer, rt devRuntime) int {
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	if rt.lookPath == nil {
		rt.lookPath = exec.LookPath
	}
	if rt.gopath == nil {
		rt.gopath = goEnvGOPATH
	}
	if rt.codegen == nil {
		rt.codegen = RunCodegen
	}

	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		fmt.Fprint(stdout, devHelpText)
		return 0
	}

	fs := flag.NewFlagSet("dev", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var dirFlag, portFlag, webPortFlag string
	fs.StringVar(&dirFlag, "dir", "", "")
	fs.StringVar(&portFlag, "port", "", "")
	fs.StringVar(&webPortFlag, "web-port", "", "")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, devHelpText)
			return 0
		}
		fmt.Fprintf(stderr, "[octarq dev] %v\n", err)
		return 1
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "[octarq dev] unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		return 1
	}
	setFlags := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })
	if setFlags["dir"] && strings.TrimSpace(dirFlag) == "" {
		fmt.Fprintln(stderr, "[octarq dev] --dir requires a directory path")
		return 1
	}
	if dirFlag == "" {
		dirFlag = "."
	}
	appDir, err := filepath.Abs(dirFlag)
	if err != nil {
		fmt.Fprintf(stderr, "[octarq dev] resolve app directory %q: %v\n", dirFlag, err)
		return 1
	}
	yamlPath := filepath.Join(appDir, "octarq.yaml")
	if info, err := os.Stat(yamlPath); err != nil || info.IsDir() {
		fmt.Fprintf(stderr, "[octarq dev] octarq.yaml not found in %s\n", appDir)
		return 1
	}

	backendPort, err := resolveDevPort("port", "--port", "OCTARQ_PORT", portFlag, setFlags["port"], os.Getenv("OCTARQ_PORT"), defaultDevPort)
	if err != nil {
		fmt.Fprintf(stderr, "[octarq dev] %v\n", err)
		return 1
	}
	webPort, err := resolveDevPort("webPort", "--web-port", "", webPortFlag, setFlags["web-port"], "", defaultDevWebPort)
	if err != nil {
		fmt.Fprintf(stderr, "[octarq dev] %v\n", err)
		return 1
	}
	if backendPort == webPort {
		fmt.Fprintf(stderr, "[octarq dev] backend port and web port must differ (both %s)\n", backendPort)
		return 1
	}

	airPath, err := resolveAir(rt)
	if err != nil {
		fmt.Fprintf(stderr, "[octarq dev] %v\n", err)
		return 1
	}
	pnpmPath, err := rt.lookPath("pnpm")
	if err != nil || strings.TrimSpace(pnpmPath) == "" {
		fmt.Fprintln(stderr, "[octarq dev] pnpm not found on PATH; install pnpm before running octarq dev")
		return 1
	}

	var codegenErr bytes.Buffer
	if code := rt.codegen([]string{"--config", yamlPath}, stdout, &codegenErr); code != 0 {
		fmt.Fprintf(stderr, "[octarq dev] codegen failed: %s\n", codegenFailureMessage(codegenErr.String(), code))
		return 1
	}
	fmt.Fprintln(stdout, "[octarq dev] types generated")

	watcher, err := startCodegenWatcher(appDir, yamlPath, stdout, stderr, rt.codegen)
	if err != nil {
		fmt.Fprintf(stderr, "[octarq dev] codegen watcher failed: %v\n", err)
		return 1
	}

	airCmd := exec.Command(airPath)
	airCmd.Dir = appDir
	airCmd.Env = withEnv(os.Environ(), map[string]string{
		"OCTARQ_PORT":            backendPort,
		"OCTARQ_LISTEN":          ":" + backendPort,
		"OCTARQ_DEV_MOUNT_PROXY": "http://localhost:" + webPort,
	})
	airCmd.Stdout = stdout
	airCmd.Stderr = stderr

	pnpmCmd := exec.Command(pnpmPath, "dev", "--", "--port", webPort)
	pnpmCmd.Dir = filepath.Join(appDir, "web")
	pnpmCmd.Env = withEnv(os.Environ(), map[string]string{
		"OCTARQ_PORT": backendPort,
	})
	pnpmCmd.Stdout = stdout
	pnpmCmd.Stderr = stderr

	airProc, err := startChild("air", airCmd)
	if err != nil {
		watcher.Stop()
		fmt.Fprintf(stderr, "[octarq dev] failed to start air: %v\n", err)
		return 1
	}
	pnpmProc, err := startChild("pnpm", pnpmCmd)
	if err != nil {
		watcher.Stop()
		stopChildren([]*childProc{airProc}, devProcessStopGrace)
		fmt.Fprintf(stderr, "[octarq dev] failed to start pnpm: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "[octarq dev] backend  http://localhost:%s/admin/\n", backendPort)
	fmt.Fprintf(stdout, "[octarq dev] app      http://localhost:%s/app/\n", backendPort)
	fmt.Fprintf(stdout, "[octarq dev] vite hmr http://localhost:%s/app/\n", webPort)

	signals := rt.signals
	if signals == nil {
		ch := make(chan os.Signal, 2)
		signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
		defer signal.Stop(ch)
		signals = ch
	}

	for {
		select {
		case <-signals:
			watcher.Stop()
			stopChildren([]*childProc{airProc, pnpmProc}, devProcessStopGrace)
			return 0
		case err := <-airProc.done:
			watcher.Stop()
			fmt.Fprintf(stderr, "[octarq dev] air exited unexpectedly: %s\n", describeChildExit(err))
			stopChildren([]*childProc{pnpmProc}, devProcessStopGrace)
			return 1
		case err := <-pnpmProc.done:
			watcher.Stop()
			fmt.Fprintf(stderr, "[octarq dev] pnpm exited unexpectedly: %s\n", describeChildExit(err))
			stopChildren([]*childProc{airProc}, devProcessStopGrace)
			return 1
		}
	}
}

func resolveDevPort(field, flagName, envName, flagValue string, flagSet bool, envValue, fallback string) (string, error) {
	value := fallback
	label := flagName
	if flagSet {
		if strings.TrimSpace(flagValue) == "" {
			return "", fmt.Errorf("%s requires a port number", flagName)
		}
		value = flagValue
	} else if envValue = strings.TrimSpace(envValue); envName != "" && envValue != "" {
		value = envValue
		label = envName
	}
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("invalid %s %q: must be a number between 1 and 65535", label, value)
	}
	return strconv.Itoa(n), nil
}

func resolveAir(rt devRuntime) (string, error) {
	airPath, err := rt.lookPath("air")
	if err == nil && strings.TrimSpace(airPath) != "" {
		return airPath, nil
	}
	if rt.gopath != nil {
		gopath, gerr := rt.gopath()
		if gerr == nil && strings.TrimSpace(gopath) != "" {
			candidate := filepath.Join(strings.TrimSpace(gopath), "bin", "air")
			if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
				return candidate, nil
			}
		}
	}
	return "", errors.New("air not found on PATH or in $(go env GOPATH)/bin; install Air with: go install github.com/air-verse/air@latest")
}

func codegenFailureMessage(output string, code int) string {
	msg := strings.TrimSpace(output)
	if msg == "" {
		return fmt.Sprintf("exit code %d", code)
	}
	return msg
}

func withEnv(base []string, overrides map[string]string) []string {
	out := make([]string, 0, len(base)+len(overrides))
	for _, entry := range base {
		key, _, _ := strings.Cut(entry, "=")
		if _, overridden := overrides[key]; overridden {
			continue
		}
		out = append(out, entry)
	}
	keys := make([]string, 0, len(overrides))
	for key := range overrides {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		out = append(out, key+"="+overrides[key])
	}
	return out
}

type childProc struct {
	name string
	cmd  *exec.Cmd
	done chan error
}

func startChild(name string, cmd *exec.Cmd) (*childProc, error) {
	prepareProcessGroup(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	proc := &childProc{name: name, cmd: cmd, done: make(chan error, 1)}
	go func() {
		proc.done <- cmd.Wait()
	}()
	return proc, nil
}

func stopChildren(procs []*childProc, grace time.Duration) {
	var wg sync.WaitGroup
	for _, proc := range procs {
		if proc == nil || proc.cmd == nil || proc.cmd.Process == nil {
			continue
		}
		wg.Add(1)
		go func(proc *childProc) {
			defer wg.Done()
			signalProcessGroup(proc.cmd, false)
			timer := time.NewTimer(grace)
			defer timer.Stop()
			select {
			case <-proc.done:
				return
			case <-timer.C:
			}
			signalProcessGroup(proc.cmd, true)
			select {
			case <-proc.done:
			case <-time.After(grace):
			}
		}(proc)
	}
	wg.Wait()
}

func describeChildExit(err error) string {
	if err == nil {
		return "exit status 0"
	}
	return err.Error()
}

type devCodegenWatcher struct {
	watcher *fsnotify.Watcher
	stop    chan struct{}
	done    chan struct{}
	once    sync.Once
}

func startCodegenWatcher(appDir, yamlPath string, stdout, stderr io.Writer, codegen func(args []string, stdout, stderr io.Writer) int) (*devCodegenWatcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := watcher.Add(appDir); err != nil {
		_ = watcher.Close()
		return nil, err
	}
	for _, sub := range []string{"cmd", "modules"} {
		if err := addDevWatchTree(watcher, filepath.Join(appDir, sub)); err != nil {
			_ = watcher.Close()
			return nil, err
		}
	}
	cw := &devCodegenWatcher{
		watcher: watcher,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
	}
	go cw.loop(appDir, yamlPath, stdout, stderr, codegen)
	return cw, nil
}

func (cw *devCodegenWatcher) Stop() {
	cw.once.Do(func() {
		close(cw.stop)
		<-cw.done
	})
}

func (cw *devCodegenWatcher) loop(appDir, yamlPath string, stdout, stderr io.Writer, codegen func(args []string, stdout, stderr io.Writer) int) {
	defer close(cw.done)
	defer cw.watcher.Close()
	var timer *time.Timer
	var timerC <-chan time.Time
	resetTimer := func() {
		if timer == nil {
			timer = time.NewTimer(devCodegenDebounce)
		} else {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(devCodegenDebounce)
		}
		timerC = timer.C
	}
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	runCodegen := func() {
		var codegenErr bytes.Buffer
		code := codegen([]string{"--config", yamlPath}, stdout, &codegenErr)
		if code != 0 {
			fmt.Fprintf(stderr, "[octarq dev] codegen failed: %s\n", codegenFailureMessage(codegenErr.String(), code))
			return
		}
		fmt.Fprintln(stdout, "[octarq dev] types regenerated")
	}

	for {
		select {
		case <-cw.stop:
			return
		case <-timerC:
			timerC = nil
			runCodegen()
		case event, ok := <-cw.watcher.Events:
			if !ok {
				return
			}
			if event.Op == fsnotify.Chmod {
				continue
			}
			if event.Has(fsnotify.Create) {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					_ = addDevWatchTree(cw.watcher, event.Name)
				}
			}
			if devPathWatched(appDir, yamlPath, event.Name) {
				resetTimer()
			}
		case err, ok := <-cw.watcher.Errors:
			if !ok {
				return
			}
			if err != nil {
				fmt.Fprintf(stderr, "[octarq dev] watcher error: %v\n", err)
			}
		}
	}
}

func addDevWatchTree(watcher *fsnotify.Watcher, root string) error {
	info, err := os.Stat(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	return filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() {
			return nil
		}
		switch entry.Name() {
		case ".git", "node_modules":
			if path != root {
				return filepath.SkipDir
			}
		}
		return watcher.Add(path)
	})
}

func devPathWatched(appDir, yamlPath, name string) bool {
	cleaned := filepath.Clean(name)
	if cleaned == filepath.Clean(yamlPath) {
		return true
	}
	for _, sub := range []string{"cmd", "modules"} {
		root := filepath.Join(appDir, sub)
		if cleaned == root || strings.HasPrefix(cleaned, root+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
