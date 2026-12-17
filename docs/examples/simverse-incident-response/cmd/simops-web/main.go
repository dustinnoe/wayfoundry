// Command simops-web compiles the Simverse Incident Response WayFoundry application
// into a single self-contained executable with an embedded mission-control web console.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	runtimepkg "runtime"
	"strings"
	"syscall"
	"time"

	"example.com/simverse-incident-response/internal/simclient"
	"example.com/simverse-incident-response/internal/wayfoundrygen"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model/providers"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8090", "HTTP listen address")
	repoFlag := flag.String("repo", "", "Path to simverse-incident-response repo (auto-detected if omitted)")
	envFlag := flag.String("environment", "development", "WayFoundry environment overlay (development, openai, anthropic, gemini, production)")
	mockLLM := flag.Bool("mock-llm", false, "Use deterministic in-process mock analyst LLM (no Ollama or API keys required)")
	stepDelayFlag := flag.Duration("step-delay", 1100*time.Millisecond, "Visual pacing delay per node so graph transitions are easy to follow (0 to disable)")
	openBrowser := flag.Bool("open", false, "Automatically open the web console in your default browser")
	flag.Parse()

	repoDir, err := resolveRepoDir(*repoFlag)
	if err != nil {
		log.Fatalf("locate simverse-incident-response config directory: %v", err)
	}

	env := strings.TrimSpace(*envFlag)
	if env == "" {
		env = "development"
	}

	hub := newEventHub()

	var baseProvider model.Provider
	llmLabel := ""
	if *mockLLM {
		baseProvider = deterministicDemoProvider{}
		llmLabel = "mock / deterministic-demo"
	} else {
		p, err := providers.BuildFromRepo(repoDir, env, "analyst_llm")
		if err != nil {
			log.Fatalf("initialize model provider (env=%s): %v (tip: pass --mock-llm for offline demo)", env, err)
		}
		baseProvider = p
		llmLabel = detectLLMLabel(repoDir, env)
	}

	srv := newServer(serverConfig{
		RepoDir:     repoDir,
		Environment: env,
		LLMLabel:    llmLabel,
		MockLLM:     *mockLLM,
		StepDelay:   *stepDelayFlag,
		Hub:         hub,
	})

	wrappedProvider := &observingProvider{
		inner:    baseProvider,
		llmLabel: llmLabel,
		onTrace:  srv.recordLLMTrace,
	}

	reg, err := wayfoundrygen.Registry(wayfoundrygen.Adapters{}, wayfoundrygen.Providers{
		AnalystLlm: wrappedProvider,
	})
	if err != nil {
		log.Fatalf("build wayfoundry registry: %v", err)
	}

	maxToolRetries := 6
	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot:        repoDir,
		Environment:     env,
		Registry:        reg,
		ContractSchemas: wayfoundrygen.ContractSchemas,
		PromptTemplates: wayfoundrygen.PromptTemplates,
		MaxToolRetries:  &maxToolRetries,
		RetrySleepFn: func(ctx context.Context, _ time.Duration) error {
			// Gentle 2s retry cadence so live outages visibly retry and can self-heal mid-demo.
			t := time.NewTimer(2 * time.Second)
			defer t.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-t.C:
				return nil
			}
		},
		FaultHook: func(boundary string) error {
			if boundary == "after_adapter_before_commit" && srv.consumeArmedCrash() {
				return fmt.Errorf("simulated SIGKILL crash after external mutation committed (before L2 SQLite commit)")
			}
			if d := srv.getStepDelay(); d > 0 && boundary == "before_node_commit" {
				time.Sleep(d)
			}
			return nil
		},
	})
	if err != nil {
		log.Fatalf("open wayfoundry runtime: %v", err)
	}
	defer func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = rt.Shutdown(shutCtx)
	}()

	srv.attachRuntime(rt)

	// Hook simclient wire-level HTTP, PAN-OS XML, and Cisco IOS SSH traces directly into the UI stream.
	simclient.SetTraceSink(srv.recordWireTrace)
	defer simclient.SetTraceSink(nil)

	// Ensure a clean baseline snapshot exists without overwriting an existing clean snapshot on restart.
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		cli := simclient.Default().Silent()
		if h, err := cli.AdminHealth(ctx); err == nil && h.Status == "ok" {
			snap, found := findPreferredBaselineSnapshot(ctx, cli)
			if !found {
				snap = baselineSnapshotName
				_ = cli.AdminSnapshot(ctx, snap)
				log.Printf("Simverse connected (%s, %d SaaS twins, %d device twins) — saved baseline snapshot %q",
					simclient.DefaultConfig().AdminBaseURL, h.SaaSTwinCount, h.DeviceTwinCount, snap)
			} else {
				log.Printf("Simverse connected (%s, %d SaaS twins, %d device twins) — using existing baseline snapshot %q",
					simclient.DefaultConfig().AdminBaseURL, h.SaaSTwinCount, h.DeviceTwinCount, snap)
			}
		} else {
			log.Printf("Simverse not yet reachable at %s (you can start it and click Refresh in the console)", simclient.DefaultConfig().AdminBaseURL)
		}
	}()

	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	url := "http://" + *addr
	if strings.HasPrefix(*addr, ":") {
		url = "http://127.0.0.1" + *addr
	}
	log.Printf("WayFoundry x Simverse Console ready at %s", url)
	log.Printf("  Repo        : %s", repoDir)
	log.Printf("  Environment : %s", env)
	log.Printf("  LLM         : %s", llmLabel)
	log.Printf("  Definition  : %s", wayfoundrygen.DefinitionDigest)

	if *openBrowser {
		go openURL(url)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("Shutting down simops-web...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
	}()

	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("http server error: %v", err)
	}
}

func resolveRepoDir(explicit string) (string, error) {
	candidates := []string{}
	if strings.TrimSpace(explicit) != "" {
		candidates = append(candidates, explicit)
	}
	candidates = append(candidates, ".")
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates, exeDir, filepath.Join(exeDir, "..", ".."))
	}
	candidates = append(candidates, filepath.Join("docs", "examples", "simverse-incident-response"))

	for _, c := range candidates {
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(abs, "config", "application.yaml")); err == nil {
			return abs, nil
		}
	}
	return "", fmt.Errorf("could not find config/application.yaml; pass --repo <path-to-simverse-incident-response>")
}

func detectLLMLabel(repoDir, env string) string {
	driver := "ollama"
	modelName := ""
	if b, err := os.ReadFile(filepath.Join(repoDir, "config", "models.yaml")); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			t := strings.TrimSpace(line)
			if strings.HasPrefix(t, "model:") {
				modelName = strings.Trim(strings.TrimSpace(strings.TrimPrefix(t, "model:")), `"'`)
				break
			}
		}
	}
	for _, rel := range []string{
		filepath.Join("config", "application.yaml"),
		filepath.Join("config", "environments", env+".yaml"),
	} {
		if b, err := os.ReadFile(filepath.Join(repoDir, rel)); err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				t := strings.TrimSpace(line)
				if strings.HasPrefix(t, "driver:") {
					driver = strings.Trim(strings.TrimSpace(strings.TrimPrefix(t, "driver:")), `"'`)
				}
			}
		}
	}
	if modelName != "" {
		return driver + " / " + modelName
	}
	return driver
}

func openURL(u string) {
	time.Sleep(350 * time.Millisecond)
	var cmd *exec.Cmd
	switch runtimepkg.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}

// deterministicDemoProvider is enabled via --mock-llm for fast offline demos.
type deterministicDemoProvider struct{}

func (deterministicDemoProvider) Invoke(_ context.Context, req model.Request) (model.Response, *model.ProviderError) {
	time.Sleep(450 * time.Millisecond) // Brief realistic pause so the live LLM node pulse is visible in demos.
	action := "monitor_only"
	rationale := "Medium-priority hygiene ticket without confirmed active C2 traffic or compromised CI tokens; route to monitor-only and transition Jira to In Review."
	if strings.Contains(req.Prompt, "SEC-102") || strings.Contains(req.Prompt, "Severity: critical") {
		action = "full_containment"
		rationale = "Confirmed critical incident: active C2 beacon to 198.51.100.44 from Workstation-04-VLAN10 (sw01 GigabitEthernet1/0/2) with compromised service account svc-ci (U00000004) and leaked GitHub PATs tok-ci-001 & tok-ci-002. Execute full identity and network containment."
	}
	payload, _ := json.Marshal(map[string]string{
		"recommended_action": action,
		"rationale":          rationale,
	})
	return model.Response{
		StructuredJSON:    payload,
		ProviderRequestID: "demo-llm-" + req.ModelCallID,
		Usage:             model.ProviderUsage(215, 64, 0),
	}, nil
}
