package main

import (
	"context"
	_ "embed"
	"sync"

	"github.com/hashicorp/go-hclog"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	sdkruntime "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"
)

const pluginVersion = "0.1.0"

//go:embed manifest.json
var manifestJSON []byte

type manager struct {
	mu     sync.Mutex
	runMu  sync.Mutex
	cfg    Config
	logger hclog.Logger
}

func newManager(logger hclog.Logger) *manager {
	return &manager{
		cfg:    defaultConfig(),
		logger: logger,
	}
}

func (m *manager) configure(_ context.Context, entries []*pluginv1.ConfigEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg = parseConfig(entries)
	m.logger.Info(
		"configured siloignore-manager",
		"roots", len(m.cfg.LibraryRoots),
		"folders", len(m.cfg.IgnoreFolderNames),
		"max_depth", m.cfg.MaxDepth,
		"dry_run", m.cfg.DryRun,
	)
	return nil
}

func (m *manager) runSync(trigger string) {
	m.mu.Lock()
	cfg := m.cfg
	m.mu.Unlock()

	if len(cfg.LibraryRoots) == 0 {
		m.logger.Info("no library_roots configured; skipping sync", "trigger", trigger)
		return
	}

	m.runMu.Lock()
	defer m.runMu.Unlock()

	results := SyncAll(cfg)
	for _, r := range results {
		if r.Err != nil {
			m.logger.Warn("siloignore sync failed", "trigger", trigger, "root", r.Root, "err", r.Err)
			continue
		}
		if r.Changed {
			action := "updated"
			if r.DryRun {
				action = "would_update"
			}
			m.logger.Info(
				"siloignore sync complete",
				"trigger", trigger,
				"root", r.Root,
				"action", action,
				"patterns", len(r.Patterns),
			)
		} else {
			m.logger.Debug("siloignore already up to date", "trigger", trigger, "root", r.Root)
		}
	}
}

type scheduledTaskServer struct {
	pluginv1.UnimplementedScheduledTaskServer
	mgr *manager
}

func (s *scheduledTaskServer) Run(_ context.Context, req *pluginv1.RunScheduledTaskRequest) (*pluginv1.RunScheduledTaskResponse, error) {
	s.mgr.runSync("scheduled:" + req.GetTaskKey())
	return &pluginv1.RunScheduledTaskResponse{}, nil
}

type eventConsumerServer struct {
	pluginv1.UnimplementedEventConsumerServer
	mgr *manager
}

func (s *eventConsumerServer) HandleEvent(_ context.Context, req *pluginv1.HandleEventRequest) (*pluginv1.HandleEventResponse, error) {
	switch req.GetEventName() {
	case "catalog.library.changed", "scan.completed":
		s.mgr.runSync("event:" + req.GetEventName())
	}
	return &pluginv1.HandleEventResponse{}, nil
}

func main() {
	logger := hclog.New(&hclog.LoggerOptions{Name: "siloignore-manager"})
	mgr := newManager(logger)
	sdkruntime.ServeManifestWithOptions(
		manifestJSON,
		pluginVersion,
		sdkruntime.CapabilityServers{
			ScheduledTask: &scheduledTaskServer{mgr: mgr},
			EventConsumer: &eventConsumerServer{mgr: mgr},
		},
		sdkruntime.WithConfigure(mgr.configure),
	)
}
