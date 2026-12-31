package cli

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/octarq-org/octarq/server/codegen"
	"gopkg.in/yaml.v3"
)

const (
	defaultCodegenOut    = "web/src/api/generated"
	defaultCodegenConfig = "octarq.yaml"
)

type codegenConfigFile struct {
	Codegen *codegenConfigSection `yaml:"codegen"`
}

type codegenConfigSection struct {
	Spec    string `yaml:"spec"`
	OpenAPI string `yaml:"openapi"`
	Out     string `yaml:"out"`
}

func RunCodegen(args []string, stdout, stderr io.Writer) int {
	return runCodegenWithStdin(args, os.Stdin, stdout, stderr)
}

func runCodegenWithStdin(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	if stdin == nil {
		stdin = bytes.NewReader(nil)
	}

	fs := flag.NewFlagSet("codegen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var specFlag string
	var outFlag string
	var configFlag string
	fs.StringVar(&specFlag, "spec", "", "")
	fs.StringVar(&outFlag, "out", "", "")
	fs.StringVar(&configFlag, "config", "", "")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "error: unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		return 1
	}

	var specSet, outSet, configSet bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "spec":
			specSet = true
		case "out":
			outSet = true
		case "config":
			configSet = true
		}
	})

	if specSet && strings.TrimSpace(specFlag) == "" {
		fmt.Fprintln(stderr, "error: --spec requires a file path or -")
		return 1
	}
	if outSet && strings.TrimSpace(outFlag) == "" {
		fmt.Fprintln(stderr, "error: --out requires a non-empty directory path")
		return 1
	}
	if configSet && strings.TrimSpace(configFlag) == "" {
		fmt.Fprintln(stderr, "error: --config requires a file path")
		return 1
	}

	var cfg *codegenConfigFile
	var cfgDir string
	if configSet {
		loaded, err := loadCodegenConfig(configFlag)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		cfg = loaded
		cfgDir = filepath.Dir(configFlag)
	} else if !specSet {
		loaded, err := loadCodegenConfig(defaultCodegenConfig)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		cfg = loaded
		cfgDir = filepath.Dir(defaultCodegenConfig)
	}

	var specBytes []byte
	var err error
	if specSet {
		if specFlag == "-" {
			specBytes, err = io.ReadAll(stdin)
			if err != nil {
				fmt.Fprintf(stderr, "error: read spec from stdin: %v\n", err)
				return 1
			}
		} else {
			specBytes, err = os.ReadFile(specFlag)
			if err != nil {
				fmt.Fprintf(stderr, "error: read spec %q: %v\n", specFlag, err)
				return 1
			}
		}
	} else {
		if cfg == nil || cfg.Codegen == nil {
			fmt.Fprintln(stderr, "error: config is missing codegen section")
			return 1
		}
		cfgSpec := strings.TrimSpace(cfg.Codegen.Spec)
		cfgOpenAPI := strings.TrimSpace(cfg.Codegen.OpenAPI)
		if cfgSpec != "" && cfgOpenAPI != "" {
			fmt.Fprintln(stderr, "error: codegen config cannot specify both spec and openapi")
			return 1
		}
		if cfgSpec == "" && cfgOpenAPI == "" {
			fmt.Fprintln(stderr, "error: codegen config must specify either spec or openapi")
			return 1
		}
		if cfgSpec != "" {
			specPath := resolveRelativePath(cfgDir, cfgSpec)
			specBytes, err = os.ReadFile(specPath)
			if err != nil {
				fmt.Fprintf(stderr, "error: read spec %q: %v\n", specPath, err)
				return 1
			}
		} else {
			specBytes, err = runOpenAPICommand(cfgOpenAPI, cfgDir)
			if err != nil {
				fmt.Fprintf(stderr, "error: %v\n", err)
				return 1
			}
		}
	}

	outDir := defaultCodegenOut
	if outSet {
		outDir = outFlag
	} else if cfg != nil && cfg.Codegen != nil && strings.TrimSpace(cfg.Codegen.Out) != "" {
		outDir = resolveRelativePath(cfgDir, strings.TrimSpace(cfg.Codegen.Out))
	} else if cfg != nil {
		outDir = resolveRelativePath(cfgDir, defaultCodegenOut)
	}

	written, err := codegen.Generate(specBytes, outDir)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "generated %d files in %s\n", len(written), outDir)
	return 0
}

func loadCodegenConfig(path string) (*codegenConfigFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	var cfg codegenConfigFile
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}
	return &cfg, nil
}

func runOpenAPICommand(command, dir string) ([]byte, error) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = dir
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		errText := strings.TrimSpace(stderr.String())
		if errText != "" {
			return nil, fmt.Errorf("run codegen.openapi command: %w: %s", err, errText)
		}
		return nil, fmt.Errorf("run codegen.openapi command: %w", err)
	}
	return stdout.Bytes(), nil
}

func resolveRelativePath(baseDir, target string) string {
	if filepath.IsAbs(target) {
		return filepath.Clean(target)
	}
	return filepath.Clean(filepath.Join(baseDir, target))
}
