package raft

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/hashicorp/raft"
)

// WaitForSnapshotSignal takes local snapshots serially. A burst of SIGUSR1
// signals can queue at most one more request while a snapshot is running.
func (m *Distributed) WaitForSnapshotSignal(ctx context.Context) error {
	requests := make(chan os.Signal, 1)
	signal.Notify(requests, syscall.SIGUSR1)
	defer signal.Stop(requests)

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-requests:
			if ctx.Err() != nil {
				return nil
			}
		}

		fmt.Fprintf(os.Stdout, "SIGUSR1 requested Raft snapshot on %s\n", m.NodeName())
		if err := m.snapshotOnSignal(); err != nil {
			fmt.Fprintf(os.Stderr, "Raft snapshot failed on %s: %v\n", m.NodeName(), err)
			continue
		}

		fmt.Fprintf(os.Stdout, "Raft snapshot completed on %s\n", m.NodeName())
	}
}

func (m *Distributed) snapshotOnSignal() error {
	err := m.Snapshot()
	if !errors.Is(err, raft.ErrNothingNewToSnapshot) || !m.isLeader() {
		return err
	}

	// After a restart, direct SQL changes leave Raft without a new applied
	// index. A leader can commit a barrier without changing application data.
	if err := m.raft.Barrier(m.conf.NetworkTimeout).Error(); err != nil {
		return fmt.Errorf("Raft barrier before snapshot: %w", err)
	}

	return m.Snapshot()
}
