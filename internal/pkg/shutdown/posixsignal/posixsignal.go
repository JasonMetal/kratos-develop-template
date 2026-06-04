// Package posixsignal provides a listener for POSIX signals.
// By default it listens for SIGINT and SIGTERM.
// When ShutdownFinish is called it exits with os.Exit(0).
//
// Extracted from operations/pkg/component-base/shutdown/shutdownmanagers/posixsignal
package posixsignal

import (
	"github.com/JasonMetal/kratos-develop-template/internal/pkg/shutdown"
	"os"
	"os/signal"
	"syscall"
)

// Name defines the shutdown manager name.
const Name = "PosixSignalManager"

// PosixSignalManager implements ShutdownManager interface that is added
// to GracefulShutdown. Initialize with NewPosixSignalManager.
type PosixSignalManager struct {
	signals []os.Signal
}

// NewPosixSignalManager initializes the PosixSignalManager.
// As arguments you can provide os.Signal-s to listen to, if none are given,
// it will default to SIGINT and SIGTERM.
func NewPosixSignalManager(sig ...os.Signal) *PosixSignalManager {
	if len(sig) == 0 {
		sig = []os.Signal{os.Interrupt, syscall.SIGTERM}
	}
	return &PosixSignalManager{signals: sig}
}

// GetName returns name of this ShutdownManager.
func (m *PosixSignalManager) GetName() string {
	return Name
}

// Start starts listening for posix signals.
func (m *PosixSignalManager) Start(gs shutdown.GSInterface) error {
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, m.signals...)
		<-c
		gs.StartShutdown(m)
	}()
	return nil
}

// ShutdownStart does nothing.
func (m *PosixSignalManager) ShutdownStart() error {
	return nil
}

// ShutdownFinish exits the app with os.Exit(0).
func (m *PosixSignalManager) ShutdownFinish() error {
	os.Exit(0)
	return nil
}
