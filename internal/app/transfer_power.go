package app

import (
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

// KeepRunning only affects background throttling. Hold it across active
// network phases so a temporary stall or a window closing cannot slow a transfer.
func (a *application) updateTransferPower(snap session.Snapshot, keepRunning func(string) func()) {
	if !snap.Quiesced {
		for _, task := range snap.Tasks {
			switch task.Phase {
			case session.PhaseMetadata, session.PhaseWaiting, session.PhaseDownloading, session.PhaseSeeding:
				if a.releaseTransferPower == nil {
					a.releaseTransferPower = keepRunning(appName + " · " + locales.MenuTransfers())
				}
				return
			}
		}
	}
	a.stopTransferPower()
}

func (a *application) stopTransferPower() {
	if a.releaseTransferPower != nil {
		a.releaseTransferPower()
		a.releaseTransferPower = nil
	}
}
