package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/katou/vigilite/internal/config"
	"github.com/katou/vigilite/internal/monitor"
	"github.com/katou/vigilite/internal/notifier"
)

func main() {
	configPath := flag.String("config", "", "path to config.json")
	runOnce := flag.Bool("once", false, "run one monitoring cycle and exit")
	flag.Parse()

	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	sender, err := notifier.New(cfg.Notifier)
	if err != nil {
		log.Fatalf("create notifier: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runner := &app{
		cfg:       cfg,
		collector: monitor.NewCollector(*cfg),
		sender:    sender,
		lastSent:  make(map[string]time.Time),
	}

	if *runOnce {
		if err := runner.runCheck(ctx); err != nil {
			log.Fatalf("monitoring cycle failed: %v", err)
		}
		return
	}

	interval := time.Duration(cfg.CheckIntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("vigilite started: interval=%s notifier=%s disk_mount=%s processes=%d",
		interval, cfg.Notifier.Type, cfg.DiskMountPoint, len(cfg.MonitorProcesses))

	if err := runner.runCheck(ctx); err != nil {
		log.Printf("initial monitoring cycle failed: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("vigilite stopped")
			return
		case <-ticker.C:
			if err := runner.runCheck(ctx); err != nil {
				log.Printf("monitoring cycle failed: %v", err)
			}
		}
	}
}

type app struct {
	cfg       *config.Config
	collector *monitor.Collector
	sender    notifier.Sender
	lastSent  map[string]time.Time
}

func (a *app) runCheck(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()

	alerts, snapshot, err := a.collector.Check(ctx)
	if err != nil {
		return err
	}
	if len(alerts) == 0 {
		log.Printf("ok: cpu=%.1f%% memory=%.1f%% disk(%s)=%.1f%%",
			snapshot.CPUPercent, snapshot.MemoryPercent, snapshot.DiskMountPoint, snapshot.DiskPercent)
		return nil
	}

	due := a.filterCooldown(alerts, time.Now())
	if len(due) == 0 {
		log.Printf("alerts suppressed by cooldown: total=%d", len(alerts))
		return nil
	}

	if err := a.sender.Send(ctx, due, snapshot); err != nil {
		return err
	}

	now := time.Now()
	for _, alert := range due {
		a.lastSent[alert.Key] = now
	}
	log.Printf("sent alerts: total=%d due=%d", len(alerts), len(due))
	return nil
}

func (a *app) filterCooldown(alerts []monitor.Alert, now time.Time) []monitor.Alert {
	cooldown := time.Duration(a.cfg.CooldownMinutes) * time.Minute
	if cooldown <= 0 {
		return alerts
	}

	due := make([]monitor.Alert, 0, len(alerts))
	for _, alert := range alerts {
		last, ok := a.lastSent[alert.Key]
		if !ok || now.Sub(last) >= cooldown {
			due = append(due, alert)
		}
	}
	return due
}
