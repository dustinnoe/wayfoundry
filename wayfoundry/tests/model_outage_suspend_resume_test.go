package tests

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/flow"
	"github.com/dustinnoe/wayfoundry/wayfoundry/generated"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/config"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
	"github.com/dustinnoe/wayfoundry/wayfoundry/model"
	"github.com/dustinnoe/wayfoundry/wayfoundry/runtime"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

type modelOutageIn struct {
	Prompt string   `json:"prompt"`
	Items  []string `json:"items,omitempty"`
}

type modelOutageState struct {
	modelOutageIn
	ReadDone   bool     `json:"read_done"`
	Answer     string   `json:"answer,omitempty"`
	ItemAnswer []string `json:"item_answer,omitempty"`
}

type modelOutageOut struct {
	ReadDone   bool     `json:"read_done"`
	Answer     string   `json:"answer,omitempty"`
	ItemAnswer []string `json:"item_answer,omitempty"`
}

type modelOutageView struct {
	Prompt string `json:"prompt"`
}

type modelOutageResp struct {
	Answer string `json:"answer"`
}

type fnModelProvider struct {
	fn func(ctx context.Context, req model.Request) (model.Response, *model.ProviderError)
}

func (f fnModelProvider) Invoke(ctx context.Context, req model.Request) (model.Response, *model.ProviderError) {
	return f.fn(ctx, req)
}

func modelOutageSingleNode(ctx flow.NodeContext, st modelOutageState) (modelOutageState, error) {
	resp, err := model.Structured[modelOutageView, modelOutageResp](ctx, "assistant", modelOutageView{Prompt: st.Prompt})
	if err != nil {
		return st, err
	}
	st.Answer = resp.Answer
	return st, nil
}

func modelOutageFinish(_ flow.NodeContext, st modelOutageState) (modelOutageOut, error) {
	return modelOutageOut{ReadDone: st.ReadDone, Answer: st.Answer, ItemAnswer: st.ItemAnswer}, nil
}

func newModelOutageL2Config(appOutagePolicy string, profile config.ModelProfile) *config.Resolved {
	cfg := config.DefaultL1("demo")
	cfg.Durability = "L2"
	cfg.OutagePolicy = appOutagePolicy
	cfg.Environment = "development"
	cfg.Storage = &config.StorageConfig{
		Metadata:  config.SQLiteMetadataConfig{Kind: "sqlite", Path: "var/wayfoundry/runtime.db"},
		Artifacts: config.FilesystemArtifactsConfig{Kind: "filesystem", Root: "var/wayfoundry/artifacts"},
	}
	cfg.Models = &config.ModelsConfig{
		SchemaVersion: wayfoundry.SpecVersion,
		Profiles: map[string]config.ModelProfile{
			"assistant": profile,
		},
	}
	return cfg
}

func TestModelOutagePolicySuspend_SingleNodeAndResume(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind model.ProviderErrorKind
	}{
		{name: "RateLimited", kind: model.ErrRateLimited},
		{name: "Unavailable", kind: model.ErrUnavailable},
		{name: "Timeout", kind: model.ErrTimeout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var down atomic.Bool
			down.Store(true)
			var calls atomic.Int32

			prov := fnModelProvider{fn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
				calls.Add(1)
				if down.Load() {
					return model.Response{}, &model.ProviderError{
						Kind:        tc.kind,
						SafeMessage: "provider outage " + string(tc.kind),
						Retryable:   true,
						Usage:       model.UnavailableUsage(),
					}
				}
				return model.Response{
					StructuredJSON: []byte(`{"answer":"recovered"}`),
					Usage:          model.ProviderUsage(10, 5, 0),
				}, nil
			}}

			gid := "demo/task/model-outage-single/v1"
			gDef := flow.Task[modelOutageIn, modelOutageState, modelOutageOut](
				flow.Models("assistant"),
				flow.Chain(modelOutageSingleNode, flow.Finish(modelOutageFinish)),
			)
			reg, err := generated.NewRegistry(
				generated.BindGraph(generated.GraphReference[modelOutageIn, modelOutageOut](gid), gDef),
				generated.BindModelProvider("mock", prov),
			)
			if err != nil {
				t.Fatalf("NewRegistry: %v", err)
			}

			m := makeManifest("demo", "L2", []manifest.GraphRecord{{
				GraphID:        gid,
				Category:       "task",
				MajorVersion:   1,
				EntryNode:      gid + "#model_outage_single_node",
				TerminalNodes:  []string{gid + "#model_outage_finish"},
				Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}}},
				DeclaredModels: []string{"assistant"},
				Nodes: []manifest.NodeRecord{
					{NodeID: gid + "#model_outage_single_node", Kind: "model", UsesModel: "assistant"},
					{NodeID: gid + "#model_outage_finish", Kind: "finish"},
				},
				Edges: []manifest.EdgeRecord{
					{EdgeID: "e1", From: gid + "#model_outage_single_node", To: gid + "#model_outage_finish", On: "succeeded"},
				},
			}}, nil)

			cfg := newModelOutageL2Config("suspend", config.ModelProfile{
				Provider:              "mock",
				Model:                 "mock-1",
				Timeout:               "5s",
				RetryCeiling:          1,
				TokenCeiling:          1000,
				CostCeilingMicrounits: 0,
				ResponseContract:      "required",
			})

			rt, err := runtime.Open(runtime.OpenOptions{
				RepoRoot:     t.TempDir(),
				Config:       cfg,
				Manifest:     m,
				Registry:     reg,
				RetrySleepFn: func(context.Context, time.Duration) error { return nil },
			})
			if err != nil {
				t.Fatalf("runtime.Open: %v", err)
			}
			defer func() { _ = rt.Shutdown(context.Background()) }()

			inBytes, _ := json.Marshal(modelOutageIn{Prompt: "hello"})
			startResp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
				GraphID:        gid,
				InputJSON:      inBytes,
				Principal:      runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
				IdempotencyKey: "model-single-" + tc.name,
				Wait:           true,
			})
			if err != nil {
				t.Fatalf("StartRun: %v", err)
			}
			if startResp.Status != "suspended" {
				rec, _ := rt.GetRun(startResp.RunID)
				t.Fatalf("expected suspended, got %q (failure=%+v)", startResp.Status, rec.Failure)
			}
			if calls.Load() != 2 { // initial + 1 retry
				t.Fatalf("expected 2 provider calls before suspend, got %d", calls.Load())
			}

			// Verify run.status_changed carries distinct reason="model_outage"
			evs, err := rt.StreamEvents(startResp.RunID, 0)
			if err != nil {
				t.Fatalf("StreamEvents: %v", err)
			}
			foundModelOutageReason := false
			for _, ev := range evs {
				if ev.Type == "run.status_changed" && ev.Data["to"] == "suspended" && ev.Data["reason"] == "model_outage" {
					foundModelOutageReason = true
					break
				}
			}
			if !foundModelOutageReason {
				t.Fatalf("expected run.status_changed(to=suspended, reason=model_outage) event")
			}

			beforeRec, _ := rt.GetRun(startResp.RunID)
			transitionsBefore := beforeRec.BudgetUsed.TransitionsUsed

			// Recover provider and resume same run_id
			down.Store(false)
			resumed, err := rt.ResumeRun(context.Background(), startResp.RunID)
			if err != nil {
				t.Fatalf("ResumeRun: %v", err)
			}
			if resumed.Status != "succeeded" {
				t.Fatalf("expected succeeded after resume, got %q (failure=%+v)", resumed.Status, resumed.Failure)
			}
			if resumed.AttemptNumber != 2 {
				t.Fatalf("expected AttemptNumber=2, got %d", resumed.AttemptNumber)
			}
			// Resuming the same model node attempt must not charge an extra transition (only finish charges +1).
			if resumed.BudgetUsed.TransitionsUsed != transitionsBefore+1 {
				t.Fatalf("expected TransitionsUsed=%d (no double charge on resumed model node), got %d", transitionsBefore+1, resumed.BudgetUsed.TransitionsUsed)
			}
			var out modelOutageOut
			if err := json.Unmarshal(resumed.OutputJSON, &out); err != nil || out.Answer != "recovered" {
				t.Fatalf("unexpected output: %s err=%v", string(resumed.OutputJSON), err)
			}
		})
	}
}

func TestModelOutagePolicySuspend_RetryAfterHonoredAndLongHintSuspends(t *testing.T) {
	t.Run("inline_retry_honors_retry_after", func(t *testing.T) {
		var calls atomic.Int32
		var sleepsMu sync.Mutex
		var sleeps []time.Duration

		prov := fnModelProvider{fn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
			if calls.Add(1) == 1 {
				return model.Response{}, &model.ProviderError{
					Kind:        model.ErrRateLimited,
					SafeMessage: "429 retry after 5s",
					Retryable:   true,
					RetryAfter:  5 * time.Second,
					Usage:       model.UnavailableUsage(),
				}
			}
			return model.Response{
				StructuredJSON: []byte(`{"answer":"after-5s"}`),
				Usage:          model.ProviderUsage(5, 5, 0),
			}, nil
		}}

		gid := "demo/task/model-retry-after-inline/v1"
		gDef := flow.Task[modelOutageIn, modelOutageState, modelOutageOut](
			flow.Models("assistant"),
			flow.Chain(modelOutageSingleNode, flow.Finish(modelOutageFinish)),
		)
		reg, _ := generated.NewRegistry(
			generated.BindGraph(generated.GraphReference[modelOutageIn, modelOutageOut](gid), gDef),
			generated.BindModelProvider("mock", prov),
		)
		m := makeManifest("demo", "L2", []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#model_outage_single_node",
			TerminalNodes:  []string{gid + "#model_outage_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}}},
			DeclaredModels: []string{"assistant"},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#model_outage_single_node", Kind: "model", UsesModel: "assistant"},
				{NodeID: gid + "#model_outage_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: gid + "#model_outage_single_node", To: gid + "#model_outage_finish", On: "succeeded"}},
		}}, nil)

		cfg := newModelOutageL2Config("suspend", config.ModelProfile{
			Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 1, TokenCeiling: 1000, ResponseContract: "required",
		})
		rt, err := runtime.Open(runtime.OpenOptions{
			RepoRoot: t.TempDir(), Config: cfg, Manifest: m, Registry: reg,
			RetrySleepFn: func(_ context.Context, d time.Duration) error {
				sleepsMu.Lock()
				sleeps = append(sleeps, d)
				sleepsMu.Unlock()
				return nil
			},
		})
		if err != nil {
			t.Fatalf("runtime.Open: %v", err)
		}
		defer func() { _ = rt.Shutdown(context.Background()) }()

		inBytes, _ := json.Marshal(modelOutageIn{Prompt: "hi"})
		resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID: gid, InputJSON: inBytes,
			Principal: runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
			Wait:      true,
		})
		if err != nil || resp.Status != "succeeded" {
			t.Fatalf("expected succeeded, got resp=%+v err=%v", resp, err)
		}
		if len(sleeps) != 1 || sleeps[0] != 5*time.Second {
			t.Fatalf("expected 1 retry sleep of 5s honoring Retry-After, got %v", sleeps)
		}
	})

	t.Run("long_retry_after_suspends_immediately_under_suspend_policy", func(t *testing.T) {
		var down atomic.Bool
		down.Store(true)
		var calls atomic.Int32
		var sleepCalls atomic.Int32

		prov := fnModelProvider{fn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
			calls.Add(1)
			if down.Load() {
				return model.Response{}, &model.ProviderError{
					Kind:        model.ErrRateLimited,
					SafeMessage: "429 retry after 120s",
					Retryable:   true,
					RetryAfter:  120 * time.Second,
					Usage:       model.UnavailableUsage(),
				}
			}
			return model.Response{StructuredJSON: []byte(`{"answer":"resumed"}`), Usage: model.ProviderUsage(5, 5, 0)}, nil
		}}

		gid := "demo/task/model-retry-after-long/v1"
		gDef := flow.Task[modelOutageIn, modelOutageState, modelOutageOut](
			flow.Models("assistant"),
			flow.Chain(modelOutageSingleNode, flow.Finish(modelOutageFinish)),
		)
		reg, _ := generated.NewRegistry(
			generated.BindGraph(generated.GraphReference[modelOutageIn, modelOutageOut](gid), gDef),
			generated.BindModelProvider("mock", prov),
		)
		m := makeManifest("demo", "L2", []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#model_outage_single_node",
			TerminalNodes:  []string{gid + "#model_outage_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}}},
			DeclaredModels: []string{"assistant"},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#model_outage_single_node", Kind: "model", UsesModel: "assistant"},
				{NodeID: gid + "#model_outage_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: gid + "#model_outage_single_node", To: gid + "#model_outage_finish", On: "succeeded"}},
		}}, nil)

		cfg := newModelOutageL2Config("suspend", config.ModelProfile{
			Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 2, TokenCeiling: 1000, ResponseContract: "required",
		})
		rt, err := runtime.Open(runtime.OpenOptions{
			RepoRoot: t.TempDir(), Config: cfg, Manifest: m, Registry: reg,
			RetrySleepFn: func(_ context.Context, _ time.Duration) error {
				sleepCalls.Add(1)
				return nil
			},
		})
		if err != nil {
			t.Fatalf("runtime.Open: %v", err)
		}
		defer func() { _ = rt.Shutdown(context.Background()) }()

		inBytes, _ := json.Marshal(modelOutageIn{Prompt: "hi"})
		resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID: gid, InputJSON: inBytes,
			Principal: runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
			Wait:      true,
		})
		if err != nil || resp.Status != "suspended" {
			t.Fatalf("expected immediate suspend on >60s Retry-After, got resp=%+v err=%v", resp, err)
		}
		if calls.Load() != 1 || sleepCalls.Load() != 0 {
			t.Fatalf("expected 1 attempt and 0 inline sleeps, got calls=%d sleeps=%d", calls.Load(), sleepCalls.Load())
		}
		rec, _ := rt.GetRun(resp.RunID)
		if rec.Failure == nil || rec.Failure.Details["retry_after_ms"] != "120000" {
			t.Fatalf("expected retry_after_ms=120000 in failure details, got %+v", rec.Failure)
		}

		down.Store(false)
		resumed, err := rt.ResumeRun(context.Background(), resp.RunID)
		if err != nil || resumed.Status != "succeeded" {
			t.Fatalf("expected succeeded on resume, got %+v err=%v", resumed, err)
		}
	})

	t.Run("long_retry_after_clamped_under_fail_policy", func(t *testing.T) {
		var sleeps []time.Duration
		prov := fnModelProvider{fn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
			return model.Response{}, &model.ProviderError{
				Kind:        model.ErrRateLimited,
				SafeMessage: "429 retry after 300s",
				Retryable:   true,
				RetryAfter:  300 * time.Second,
				Usage:       model.UnavailableUsage(),
			}
		}}

		gid := "demo/task/model-retry-after-clamped/v1"
		gDef := flow.Task[modelOutageIn, modelOutageState, modelOutageOut](
			flow.Models("assistant"),
			flow.Chain(modelOutageSingleNode, flow.Finish(modelOutageFinish)),
		)
		reg, _ := generated.NewRegistry(
			generated.BindGraph(generated.GraphReference[modelOutageIn, modelOutageOut](gid), gDef),
			generated.BindModelProvider("mock", prov),
		)
		m := makeManifest("demo", "L2", []manifest.GraphRecord{{
			GraphID:        gid,
			Category:       "task",
			MajorVersion:   1,
			EntryNode:      gid + "#model_outage_single_node",
			TerminalNodes:  []string{gid + "#model_outage_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}}},
			DeclaredModels: []string{"assistant"},
			Nodes: []manifest.NodeRecord{
				{NodeID: gid + "#model_outage_single_node", Kind: "model", UsesModel: "assistant"},
				{NodeID: gid + "#model_outage_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: gid + "#model_outage_single_node", To: gid + "#model_outage_finish", On: "succeeded"}},
		}}, nil)

		cfg := newModelOutageL2Config("fail", config.ModelProfile{
			Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 1, TokenCeiling: 1000, ResponseContract: "required",
		})
		rt, err := runtime.Open(runtime.OpenOptions{
			RepoRoot: t.TempDir(), Config: cfg, Manifest: m, Registry: reg,
			RetrySleepFn: func(_ context.Context, d time.Duration) error {
				sleeps = append(sleeps, d)
				return nil
			},
		})
		if err != nil {
			t.Fatalf("runtime.Open: %v", err)
		}
		defer func() { _ = rt.Shutdown(context.Background()) }()

		inBytes, _ := json.Marshal(modelOutageIn{Prompt: "hi"})
		resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
			GraphID: gid, InputJSON: inBytes,
			Principal: runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
			Wait:      true,
		})
		if err != nil || resp.Status != "failed" {
			t.Fatalf("expected failed under fail policy, got resp=%+v err=%v", resp, err)
		}
		if len(sleeps) != 1 || sleeps[0] != 60*time.Second {
			t.Fatalf("expected clamped inline sleep of 60s, got %v", sleeps)
		}
	})
}

func TestModelOutagePolicy_PerProfileOverride(t *testing.T) {
	for _, tc := range []struct {
		name           string
		appPolicy      string
		profilePolicy  string
		expectedStatus string
	}{
		{name: "GlobalSuspendProfileFail", appPolicy: "suspend", profilePolicy: "fail", expectedStatus: "failed"},
		{name: "GlobalFailProfileSuspend", appPolicy: "fail", profilePolicy: "suspend", expectedStatus: "suspended"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prov := fnModelProvider{fn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
				return model.Response{}, &model.ProviderError{
					Kind:        model.ErrUnavailable,
					SafeMessage: "503 unavailable",
					Retryable:   true,
					Usage:       model.UnavailableUsage(),
				}
			}}

			gid := "demo/task/model-profile-override/v1"
			gDef := flow.Task[modelOutageIn, modelOutageState, modelOutageOut](
				flow.Models("assistant"),
				flow.Chain(modelOutageSingleNode, flow.Finish(modelOutageFinish)),
			)
			reg, _ := generated.NewRegistry(
				generated.BindGraph(generated.GraphReference[modelOutageIn, modelOutageOut](gid), gDef),
				generated.BindModelProvider("mock", prov),
			)
			m := makeManifest("demo", "L2", []manifest.GraphRecord{{
				GraphID:        gid,
				Category:       "task",
				MajorVersion:   1,
				EntryNode:      gid + "#model_outage_single_node",
				TerminalNodes:  []string{gid + "#model_outage_finish"},
				Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}}},
				DeclaredModels: []string{"assistant"},
				Nodes: []manifest.NodeRecord{
					{NodeID: gid + "#model_outage_single_node", Kind: "model", UsesModel: "assistant"},
					{NodeID: gid + "#model_outage_finish", Kind: "finish"},
				},
				Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: gid + "#model_outage_single_node", To: gid + "#model_outage_finish", On: "succeeded"}},
			}}, nil)

			cfg := newModelOutageL2Config(tc.appPolicy, config.ModelProfile{
				Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 0, TokenCeiling: 1000, ResponseContract: "required",
				OutagePolicy: tc.profilePolicy,
			})
			rt, err := runtime.Open(runtime.OpenOptions{RepoRoot: t.TempDir(), Config: cfg, Manifest: m, Registry: reg})
			if err != nil {
				t.Fatalf("runtime.Open: %v", err)
			}
			defer func() { _ = rt.Shutdown(context.Background()) }()

			inBytes, _ := json.Marshal(modelOutageIn{Prompt: "hi"})
			resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
				GraphID: gid, InputJSON: inBytes,
				Principal: runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
				Wait:      true,
			})
			if err != nil {
				t.Fatalf("StartRun: %v", err)
			}
			if resp.Status != tc.expectedStatus {
				t.Fatalf("expected status %q, got %q", tc.expectedStatus, resp.Status)
			}
		})
	}
}

func TestModelOutagePolicySuspend_NonRecoverableNeverSuspends(t *testing.T) {
	for _, tc := range []struct {
		name           string
		modelCallLimit int64
		tokenCeiling   int64
		providerFn     func(ctx context.Context, req model.Request) (model.Response, *model.ProviderError)
	}{
		{
			name:           "ErrRefused",
			modelCallLimit: 10,
			tokenCeiling:   1000,
			providerFn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
				return model.Response{}, &model.ProviderError{Kind: model.ErrRefused, SafeMessage: "refused", Retryable: false, Usage: model.UnavailableUsage()}
			},
		},
		{
			name:           "ErrInvalidResponse",
			modelCallLimit: 10,
			tokenCeiling:   1000,
			providerFn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
				return model.Response{}, &model.ProviderError{Kind: model.ErrInvalidResponse, SafeMessage: "bad request", Retryable: false, Usage: model.UnavailableUsage()}
			},
		},
		{
			name:           "ErrInternalNonRetryable",
			modelCallLimit: 10,
			tokenCeiling:   1000,
			providerFn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
				return model.Response{}, &model.ProviderError{Kind: model.ErrInternal, SafeMessage: "encode bug", Retryable: false, Usage: model.UnavailableUsage()}
			},
		},
		{
			name:           "MalformedStructuredJSON",
			modelCallLimit: 10,
			tokenCeiling:   1000,
			providerFn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
				return model.Response{StructuredJSON: []byte(`not-json`), Usage: model.UnavailableUsage()}, nil
			},
		},
		{
			name:           "NoRemainingModelCallBudget",
			modelCallLimit: 1,
			tokenCeiling:   1000,
			providerFn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
				return model.Response{}, &model.ProviderError{Kind: model.ErrUnavailable, SafeMessage: "503", Retryable: true, Usage: model.UnavailableUsage()}
			},
		},
		{
			name:           "TokenCeilingExhausted",
			modelCallLimit: 10,
			tokenCeiling:   10,
			providerFn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
				return model.Response{}, &model.ProviderError{Kind: model.ErrUnavailable, SafeMessage: "503", Retryable: true, Usage: model.ProviderUsage(10, 5, 0)}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gid := "demo/task/model-nonrec/v1"
			gDef := flow.Task[modelOutageIn, modelOutageState, modelOutageOut](
				flow.Models("assistant"),
				flow.Chain(modelOutageSingleNode, flow.Finish(modelOutageFinish)),
			)
			reg, _ := generated.NewRegistry(
				generated.BindGraph(generated.GraphReference[modelOutageIn, modelOutageOut](gid), gDef),
				generated.BindModelProvider("mock", fnModelProvider{fn: tc.providerFn}),
			)
			m := makeManifest("demo", "L2", []manifest.GraphRecord{{
				GraphID:        gid,
				Category:       "task",
				MajorVersion:   1,
				EntryNode:      gid + "#model_outage_single_node",
				TerminalNodes:  []string{gid + "#model_outage_finish"},
				Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}}},
				DeclaredModels: []string{"assistant"},
				Nodes: []manifest.NodeRecord{
					{NodeID: gid + "#model_outage_single_node", Kind: "model", UsesModel: "assistant"},
					{NodeID: gid + "#model_outage_finish", Kind: "finish"},
				},
				Edges: []manifest.EdgeRecord{{EdgeID: "e1", From: gid + "#model_outage_single_node", To: gid + "#model_outage_finish", On: "succeeded"}},
			}}, nil)
			m.Graphs[0].Limits.ModelCalls = tc.modelCallLimit
			if dig, derr := m.ComputeDefinitionDigest(); derr == nil {
				m.DefinitionDigest = dig
			}

			cfg := newModelOutageL2Config("suspend", config.ModelProfile{
				Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 0, TokenCeiling: tc.tokenCeiling, ResponseContract: "required",
			})
			rt, err := runtime.Open(runtime.OpenOptions{RepoRoot: t.TempDir(), Config: cfg, Manifest: m, Registry: reg})
			if err != nil {
				t.Fatalf("runtime.Open: %v", err)
			}
			defer func() { _ = rt.Shutdown(context.Background()) }()

			inBytes, _ := json.Marshal(modelOutageIn{Prompt: "hi"})
			resp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
				GraphID: gid, InputJSON: inBytes,
				Principal: runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
				Wait:      true,
			})
			if err != nil {
				t.Fatalf("StartRun: %v", err)
			}
			if resp.Status != "failed" {
				t.Fatalf("expected non-recoverable case %s to fail (not suspend), got %q", tc.name, resp.Status)
			}
		})
	}
}

var modelOutageReadRef = generated.ToolReference[outageIn, outageOut]("demo/tool/model_outage/read/v1")

func modelOutageParallelFork(_ flow.NodeContext, st modelOutageState) (modelOutageState, error) {
	return st, nil
}

func modelOutageParallelRead(ctx flow.NodeContext, st modelOutageState) (modelOutageState, error) {
	res := tool.Call(ctx, modelOutageReadRef, outageIn{Target: "svc-a"})
	if res.Status() != tool.StatusOK {
		return st, res.Err()
	}
	st.ReadDone = true
	return st, nil
}

func modelOutageParallelModel(ctx flow.NodeContext, st modelOutageState) (modelOutageState, error) {
	resp, err := model.Structured[modelOutageView, modelOutageResp](ctx, "assistant", modelOutageView{Prompt: st.Prompt})
	if err != nil {
		return st, err
	}
	st.Answer = resp.Answer
	return st, nil
}

func modelOutageParallelJoin(_ flow.NodeContext, br flow.Branches[modelOutageState]) (modelOutageState, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() != flow.BranchSucceeded {
			return st, b.Err()
		}
		bs, _ := b.State()
		if i == 0 {
			st.ReadDone = bs.ReadDone
		} else {
			st.Answer = bs.Answer
		}
	}
	return st, nil
}

func TestModelOutagePolicySuspend_ParallelReusesSiblingAndResumes(t *testing.T) {
	var readCalls, modelCalls atomic.Int32
	var modelDown atomic.Bool
	modelDown.Store(true)

	readSpec := tool.Read[outageIn, outageOut](
		func(_ tool.Context, _ outageIn) tool.Outcome[outageOut] {
			readCalls.Add(1)
			return tool.OK(outageOut{Done: true})
		},
		tool.Scope("svc:{target}"),
	)
	prov := fnModelProvider{fn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
		modelCalls.Add(1)
		if modelDown.Load() {
			return model.Response{}, &model.ProviderError{Kind: model.ErrUnavailable, SafeMessage: "503", Retryable: true, Usage: model.UnavailableUsage()}
		}
		return model.Response{StructuredJSON: []byte(`{"answer":"parallel-ok"}`), Usage: model.ProviderUsage(5, 5, 0)}, nil
	}}

	gid := "demo/task/model-parallel/v1"
	tid := "demo/tool/model_outage/read/v1"
	gDef := flow.Task[modelOutageIn, modelOutageState, modelOutageOut](
		flow.Uses(modelOutageReadRef),
		flow.Models("assistant"),
		flow.Edges(
			flow.StartAt(modelOutageParallelFork),
			flow.Edge(modelOutageParallelJoin, flow.Finish(modelOutageFinish)),
		),
		flow.Parallel("mix", modelOutageParallelFork, modelOutageParallelRead, modelOutageParallelModel).
			Join(modelOutageParallelJoin),
	)
	reg, err := generated.NewRegistry(
		generated.BindTool(modelOutageReadRef, readSpec, nil),
		generated.BindGraph(generated.GraphReference[modelOutageIn, modelOutageOut](gid), gDef),
		generated.BindModelProvider("mock", prov),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}

	m := makeManifest("demo", "L2", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#model_outage_parallel_fork",
		TerminalNodes:  []string{gid + "#model_outage_finish"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}}},
		DeclaredTools:  []string{tid},
		DeclaredModels: []string{"assistant"},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#model_outage_parallel_fork", Kind: "deterministic"},
			{NodeID: gid + "#model_outage_parallel_read", Kind: "tool"},
			{NodeID: gid + "#model_outage_parallel_model", Kind: "model", UsesModel: "assistant"},
			{NodeID: gid + "#model_outage_parallel_join", Kind: "join"},
			{NodeID: gid + "#model_outage_finish", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: "e1", From: gid + "#model_outage_parallel_fork", To: gid + "#model_outage_parallel_read", On: "succeeded"},
			{EdgeID: "e2", From: gid + "#model_outage_parallel_fork", To: gid + "#model_outage_parallel_model", On: "succeeded"},
			{EdgeID: "e3", From: gid + "#model_outage_parallel_read", To: gid + "#model_outage_parallel_join", On: "succeeded"},
			{EdgeID: "e4", From: gid + "#model_outage_parallel_model", To: gid + "#model_outage_parallel_join", On: "succeeded"},
			{EdgeID: "e5", From: gid + "#model_outage_parallel_join", To: gid + "#model_outage_finish", On: "succeeded"},
		},
		ParallelGroups: []manifest.ParallelGroupRecord{{
			GroupID:          gid + "#parallel/mix",
			ForkNode:         gid + "#model_outage_parallel_fork",
			BranchEntryNodes: []string{gid + "#model_outage_parallel_read", gid + "#model_outage_parallel_model"},
			JoinNode:         gid + "#model_outage_parallel_join",
			EffectMode:       "pure_or_read",
		}},
	}}, []manifest.ToolRecord{{
		ToolID: tid, InputSchema: "demo/contract/in/v1", OutputSchema: "demo/contract/out/v1",
		Effects: []string{"read"}, ResourceScopes: []string{"svc:{target}"}, RetryPolicy: "safe_retry",
		ToolDefinitionDigest: "sha256:4444444444444444444444444444444444444444444444444444444444444444",
	}})

	cfg := newModelOutageL2Config("suspend", config.ModelProfile{
		Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 1, TokenCeiling: 1000, ResponseContract: "required",
	})
	rt, err := runtime.Open(runtime.OpenOptions{
		RepoRoot: t.TempDir(), Config: cfg, Manifest: m, Registry: reg,
		RetrySleepFn: func(context.Context, time.Duration) error { return nil },
	})
	if err != nil {
		t.Fatalf("runtime.Open: %v", err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	inBytes, _ := json.Marshal(modelOutageIn{Prompt: "hello"})
	startResp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: inBytes,
		Principal: runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
		Wait:      true,
	})
	if err != nil || startResp.Status != "suspended" {
		t.Fatalf("expected suspended, got resp=%+v err=%v", startResp, err)
	}
	if readCalls.Load() != 1 || modelCalls.Load() != 2 {
		t.Fatalf("expected readCalls=1 modelCalls=2, got read=%d model=%d", readCalls.Load(), modelCalls.Load())
	}

	modelDown.Store(false)
	resumed, err := rt.ResumeRun(context.Background(), startResp.RunID)
	if err != nil || resumed.Status != "succeeded" {
		t.Fatalf("expected succeeded after resume, got %+v err=%v", resumed, err)
	}
	if readCalls.Load() != 1 {
		t.Fatalf("expected settled sibling read branch NOT re-executed on resume, got readCalls=%d", readCalls.Load())
	}
	var out modelOutageOut
	if err := json.Unmarshal(resumed.OutputJSON, &out); err != nil || !out.ReadDone || out.Answer != "parallel-ok" {
		t.Fatalf("unexpected output: %s err=%v", string(resumed.OutputJSON), err)
	}
}

func modelOutageColSelect(_ flow.NodeContext, st modelOutageState) ([]string, error) {
	return st.Items, nil
}
func modelOutageColKey(item string) string { return item }
func modelOutageColItem(ctx flow.NodeContext, st modelOutageState, item string) (modelOutageState, error) {
	resp, err := model.Structured[modelOutageView, modelOutageResp](ctx, "assistant", modelOutageView{Prompt: item})
	if err != nil {
		return st, err
	}
	st.Answer = resp.Answer
	return st, nil
}
func modelOutageColJoin(_ flow.NodeContext, br flow.Branches[modelOutageState]) (modelOutageState, error) {
	st := br.Base()
	for i := 0; i < br.Len(); i++ {
		b := br.At(i)
		if b.Status() != flow.BranchSucceeded {
			return st, b.Err()
		}
		bs, _ := b.State()
		st.ItemAnswer = append(st.ItemAnswer, bs.Answer)
	}
	return st, nil
}

func TestModelOutagePolicySuspend_CollectionReusesSettledItemsAndResumes(t *testing.T) {
	var item0Calls, item1Calls atomic.Int32
	var item1Down atomic.Bool
	item1Down.Store(true)

	prov := fnModelProvider{fn: func(_ context.Context, req model.Request) (model.Response, *model.ProviderError) {
		if strings.Contains(req.Prompt, "item-0") {
			item0Calls.Add(1)
			return model.Response{StructuredJSON: []byte(`{"answer":"ans-0"}`), Usage: model.ProviderUsage(4, 4, 0)}, nil
		}
		item1Calls.Add(1)
		if item1Down.Load() {
			return model.Response{}, &model.ProviderError{Kind: model.ErrRateLimited, SafeMessage: "429", Retryable: true, Usage: model.UnavailableUsage()}
		}
		return model.Response{StructuredJSON: []byte(`{"answer":"ans-1"}`), Usage: model.ProviderUsage(4, 4, 0)}, nil
	}}

	gid := "demo/task/model-collection/v1"
	gDef := flow.Task[modelOutageIn, modelOutageState, modelOutageOut](
		flow.Models("assistant"),
		flow.Edges(
			flow.StartAt(modelOutageColSelect),
			flow.Edge(modelOutageColJoin, flow.Finish(modelOutageFinish)),
		),
		flow.Collection[modelOutageState, string]("items", modelOutageColSelect, modelOutageColKey, modelOutageColItem).Max(4).Join(modelOutageColJoin),
	)
	reg, err := generated.NewRegistry(
		generated.BindGraph(generated.GraphReference[modelOutageIn, modelOutageOut](gid), gDef),
		generated.BindModelProvider("mock", prov),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}

	m := makeManifest("demo", "L2", []manifest.GraphRecord{{
		GraphID:        gid,
		Category:       "task",
		MajorVersion:   1,
		EntryNode:      gid + "#model_outage_col_select",
		TerminalNodes:  []string{gid + "#model_outage_finish"},
		Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}, {InputField: "items", StateField: "items"}}},
		DeclaredModels: []string{"assistant"},
		Nodes: []manifest.NodeRecord{
			{NodeID: gid + "#model_outage_col_select", Kind: "deterministic"},
			{NodeID: gid + "#model_outage_col_item", Kind: "model", UsesModel: "assistant"},
			{NodeID: gid + "#model_outage_col_join", Kind: "join"},
			{NodeID: gid + "#model_outage_finish", Kind: "finish"},
		},
		Edges: []manifest.EdgeRecord{
			{EdgeID: "e1", From: gid + "#model_outage_col_select", To: gid + "#model_outage_col_item", On: "succeeded"},
			{EdgeID: "e2", From: gid + "#model_outage_col_item", To: gid + "#model_outage_col_join", On: "succeeded"},
			{EdgeID: "e3", From: gid + "#model_outage_col_join", To: gid + "#model_outage_finish", On: "succeeded"},
		},
		Collections: []manifest.CollectionRecord{{
			CollectionID: "items",
			Selector:     gid + "#model_outage_col_select",
			Item:         gid + "#model_outage_col_item",
			Join:         gid + "#model_outage_col_join",
			MaxItems:     4,
			EffectMode:   "pure_or_read",
		}},
	}}, nil)

	cfg := newModelOutageL2Config("suspend", config.ModelProfile{
		Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 0, TokenCeiling: 1000, ResponseContract: "required",
	})
	rt, err := runtime.Open(runtime.OpenOptions{RepoRoot: t.TempDir(), Config: cfg, Manifest: m, Registry: reg})
	if err != nil {
		t.Fatalf("runtime.Open: %v", err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	inBytes, _ := json.Marshal(modelOutageIn{Prompt: "col", Items: []string{"item-0", "item-1"}})
	startResp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: gid, InputJSON: inBytes,
		Principal: runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
		Wait:      true,
	})
	if err != nil || startResp.Status != "suspended" {
		t.Fatalf("expected suspended, got resp=%+v err=%v", startResp, err)
	}
	if item0Calls.Load() != 1 || item1Calls.Load() != 1 {
		t.Fatalf("expected item0=1 item1=1 before suspend, got %d/%d", item0Calls.Load(), item1Calls.Load())
	}

	item1Down.Store(false)
	resumed, err := rt.ResumeRun(context.Background(), startResp.RunID)
	if err != nil || resumed.Status != "succeeded" {
		t.Fatalf("expected succeeded after resume, got %+v err=%v", resumed, err)
	}
	if item0Calls.Load() != 1 {
		t.Fatalf("expected settled collection item-0 NOT re-executed on resume, got item0Calls=%d", item0Calls.Load())
	}
	var out modelOutageOut
	if err := json.Unmarshal(resumed.OutputJSON, &out); err != nil || len(out.ItemAnswer) != 2 || out.ItemAnswer[0] != "ans-0" || out.ItemAnswer[1] != "ans-1" {
		t.Fatalf("unexpected output: %s err=%v", string(resumed.OutputJSON), err)
	}
}

var childModelGraphRef = generated.GraphReference[modelOutageIn, modelOutageOut]("demo/context/child-model/v1")

func mapParentToChild(st modelOutageState) (modelOutageIn, error) {
	return modelOutageIn{Prompt: st.Prompt}, nil
}
func reduceChildToParent(_ flow.NodeContext, st modelOutageState, childOut modelOutageOut) (modelOutageState, error) {
	st.Answer = childOut.Answer
	return st, nil
}

func TestModelOutagePolicySuspend_ChildSubgraphResumesCleanly(t *testing.T) {
	var down atomic.Bool
	down.Store(true)

	prov := fnModelProvider{fn: func(_ context.Context, _ model.Request) (model.Response, *model.ProviderError) {
		if down.Load() {
			return model.Response{}, &model.ProviderError{Kind: model.ErrUnavailable, SafeMessage: "503", Retryable: true, Usage: model.UnavailableUsage()}
		}
		return model.Response{StructuredJSON: []byte(`{"answer":"from-child"}`), Usage: model.ProviderUsage(5, 5, 0)}, nil
	}}

	parentID := "demo/orchestrator/parent-model/v1"
	childID := "demo/context/child-model/v1"

	childDef := flow.ContextGraph[modelOutageIn, modelOutageState, modelOutageOut](
		flow.Models("assistant"),
		flow.Chain(modelOutageSingleNode, flow.Finish(modelOutageFinish)),
	)
	callChild := flow.Call(mapParentToChild, childModelGraphRef).Reduce(reduceChildToParent)
	parentDef := flow.Orchestrator[modelOutageIn, modelOutageState, modelOutageOut](
		flow.Chain(callChild, flow.Finish(modelOutageFinish)),
	)

	reg, err := generated.NewRegistry(
		generated.BindGraph(childModelGraphRef, childDef),
		generated.BindGraph(generated.GraphReference[modelOutageIn, modelOutageOut](parentID), parentDef),
		generated.BindModelProvider("mock", prov),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}

	m := makeManifest("demo", "L2", []manifest.GraphRecord{
		{
			GraphID:        childID,
			Category:       "context",
			MajorVersion:   1,
			EntryNode:      childID + "#model_outage_single_node",
			TerminalNodes:  []string{childID + "#model_outage_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}}},
			DeclaredModels: []string{"assistant"},
			Nodes: []manifest.NodeRecord{
				{NodeID: childID + "#model_outage_single_node", Kind: "model", UsesModel: "assistant"},
				{NodeID: childID + "#model_outage_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "ce1", From: childID + "#model_outage_single_node", To: childID + "#model_outage_finish", On: "succeeded"}},
		},
		{
			GraphID:        parentID,
			Category:       "orchestrator",
			MajorVersion:   1,
			EntryNode:      parentID + "#map_parent_to_child",
			TerminalNodes:  []string{parentID + "#model_outage_finish"},
			Initialization: manifest.InitializationRecord{Mode: "generated", Mappings: []manifest.FieldMapping{{InputField: "prompt", StateField: "prompt"}}},
			Nodes: []manifest.NodeRecord{
				{NodeID: parentID + "#map_parent_to_child", Kind: "subgraph", UsesGraph: childID, Reducer: "reduce_child_to_parent"},
				{NodeID: parentID + "#model_outage_finish", Kind: "finish"},
			},
			Edges: []manifest.EdgeRecord{{EdgeID: "pe1", From: parentID + "#map_parent_to_child", To: parentID + "#model_outage_finish", On: "succeeded"}},
		},
	}, nil)

	cfg := newModelOutageL2Config("suspend", config.ModelProfile{
		Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 0, TokenCeiling: 1000, ResponseContract: "required",
	})
	rt, err := runtime.Open(runtime.OpenOptions{RepoRoot: t.TempDir(), Config: cfg, Manifest: m, Registry: reg})
	if err != nil {
		t.Fatalf("runtime.Open: %v", err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	inBytes, _ := json.Marshal(modelOutageIn{Prompt: "sub"})
	startResp, err := rt.StartRun(context.Background(), runtime.StartRunRequest{
		GraphID: parentID, InputJSON: inBytes,
		Principal: runtime.Principal{PrincipalID: "op-1", PrincipalClass: "operator", AuthenticationMethod: "mtls", Assurance: "high"},
		Wait:      true,
	})
	if err != nil || startResp.Status != "suspended" {
		t.Fatalf("expected parent run suspended on child model outage, got resp=%+v err=%v", startResp, err)
	}

	down.Store(false)
	resumed, err := rt.ResumeRun(context.Background(), startResp.RunID)
	if err != nil || resumed.Status != "succeeded" {
		t.Fatalf("expected succeeded after resume, got %+v err=%v", resumed, err)
	}
	var out modelOutageOut
	if err := json.Unmarshal(resumed.OutputJSON, &out); err != nil || out.Answer != "from-child" {
		t.Fatalf("unexpected output: %s err=%v", string(resumed.OutputJSON), err)
	}
}

func TestModelOutagePolicy_ConfigValidationAndDigest(t *testing.T) {
	writeFile := func(t *testing.T, path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("L1_rejects_profile_suspend", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "config", "application.yaml"), `schema_version: "0.1.0-alpha"
application_id: demo
runtime_spec_version: "0.1.0-alpha"
durability: L1
`)
		writeFile(t, filepath.Join(dir, "config", "models.yaml"), `schema_version: "0.1.0-alpha"
profiles:
  assistant:
    provider: mock
    model: mock-1
    timeout: 5s
    retry_ceiling: 1
    token_ceiling: 1000
    cost_ceiling_microunits: 0
    response_contract: required
    outage_policy: suspend
`)
		if _, err := config.Load(config.LoadOptions{RepoRoot: dir, Environment: "test"}); err == nil || !strings.Contains(err.Error(), "WF-CONFIG-008") {
			t.Fatalf("expected WF-CONFIG-008 error for L1 + profile outage_policy=suspend, got %v", err)
		}
	})

	t.Run("L2_with_CLI_L1_override_degrades_profile_suspend_to_fail", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "config", "application.yaml"), `schema_version: "0.1.0-alpha"
application_id: demo
runtime_spec_version: "0.1.0-alpha"
durability: L2
`)
		writeFile(t, filepath.Join(dir, "config", "models.yaml"), `schema_version: "0.1.0-alpha"
profiles:
  assistant:
    provider: mock
    model: mock-1
    timeout: 5s
    retry_ceiling: 1
    token_ceiling: 1000
    cost_ceiling_microunits: 0
    response_contract: required
    outage_policy: suspend
`)
		resolved, err := config.Load(config.LoadOptions{RepoRoot: dir, Environment: "test", Durability: "L1"})
		if err != nil {
			t.Fatalf("unexpected error on CLI L1 override: %v", err)
		}
		if got := resolved.EffectiveModelOutagePolicy(resolved.Models.Profiles["assistant"]); got != "fail" {
			t.Fatalf("expected degraded policy fail, got %q", got)
		}
	})

	t.Run("invalid_profile_outage_policy_rejected", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "config", "application.yaml"), `schema_version: "0.1.0-alpha"
application_id: demo
runtime_spec_version: "0.1.0-alpha"
durability: L2
`)
		writeFile(t, filepath.Join(dir, "config", "models.yaml"), `schema_version: "0.1.0-alpha"
profiles:
  assistant:
    provider: mock
    model: mock-1
    timeout: 5s
    retry_ceiling: 1
    token_ceiling: 1000
    cost_ceiling_microunits: 0
    response_contract: required
    outage_policy: bogus
`)
		if _, err := config.Load(config.LoadOptions{RepoRoot: dir, Environment: "development"}); err == nil {
			t.Fatalf("expected error for invalid profile outage_policy")
		}
	})

	t.Run("GraphConfigurationDigest_tracks_outage_policy_changes", func(t *testing.T) {
		cfgFail := newModelOutageL2Config("fail", config.ModelProfile{
			Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 1, TokenCeiling: 1000, ResponseContract: "required",
		})
		cfgSuspend := newModelOutageL2Config("suspend", config.ModelProfile{
			Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 1, TokenCeiling: 1000, ResponseContract: "required",
		})
		cfgProfSuspend := newModelOutageL2Config("fail", config.ModelProfile{
			Provider: "mock", Model: "mock-1", Timeout: "5s", RetryCeiling: 1, TokenCeiling: 1000, ResponseContract: "required", OutagePolicy: "suspend",
		})
		d1, err := cfgFail.GraphConfigurationDigest([]string{"demo/task/a/v1"}, nil, []string{"assistant"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		d2, err := cfgSuspend.GraphConfigurationDigest([]string{"demo/task/a/v1"}, nil, []string{"assistant"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		d3, err := cfgProfSuspend.GraphConfigurationDigest([]string{"demo/task/a/v1"}, nil, []string{"assistant"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if d1 == d2 || d1 == d3 || d2 == d3 {
			t.Fatalf("expected distinct GraphConfigurationDigest values, got d1=%s d2=%s d3=%s", d1, d2, d3)
		}
	})
}
