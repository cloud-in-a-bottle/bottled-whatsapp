// Package whatsapp is what's specific to WhatsApp: mautrix-whatsapp's connector and its settings, and the UI's
// branding.
package whatsapp

import (
	"fmt"
	"time"

	"go.mau.fi/mautrix-whatsapp/pkg/connector"
	"go.mau.fi/mautrix-whatsapp/pkg/waid"
	"gopkg.in/yaml.v3"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/bridgeconfig"

	"github.com/cloud-in-a-bottle/bottled-bridge-core/bridge"
)

// DBOwner marks the bridge database as this app's, so it isn't mistaken for another program's.
const DBOwner = "bottled-whatsapp"

// WhatsApp's own limit for documents is 2GB; this only bounds what the bridge will download.
const maxFileSize = 2 * 1024 * 1024 * 1024

// How far back to ask the phone for history when linking. mautrix-whatsapp notes that the phone seems to cap the days
// at around 3 years, and that asking for more doesn't break anything. The connector only sends these if all three
// are set; the size and quota are generous so as not to be what limits the transfer.
const (
	fullHistoryDays    = 3650
	fullHistorySizeMB  = 10 * 1024
	fullHistoryQuotaMB = 100 * 1024
)

// Options sets up the bridge with mautrix-whatsapp's connector.
func Options() (bridge.Options, error) {
	wa := &connector.WhatsAppConnector{}
	if err := yaml.Unmarshal([]byte(connector.ExampleConfig), &wa.Config); err != nil {
		return bridge.Options{}, fmt.Errorf("failed to load connector defaults: %w", err)
	}
	// How this server shows up in the phone's list of linked devices.
	wa.Config.OSName = "Bottled WhatsApp"
	// Your own name for a contact first, as the WhatsApp app shows it, without the bridge's " (WA)" suffix.
	wa.Config.DisplaynameTemplate = `{{or .FullName .BusinessName .PushName .Phone "Unknown user"}}`
	// Status updates would be one more chat in the list, holding every contact's stories.
	wa.Config.EnableStatusBroadcast = false
	// No lottieconverter or ffmpeg in the image: animated stickers stay as the Lottie JSON WhatsApp sends.
	wa.Config.AnimatedSticker.Target = "disable"
	// Ask the phone for the whole history when linking (WhatsApp's own one-time transfer to a new linked device),
	// rather than the default of about 3 months. The phone decides what it actually sends.
	wa.Config.HistorySync.RequestFullSync = true
	wa.Config.HistorySync.FullSyncConfig.DaysLimit = fullHistoryDays
	wa.Config.HistorySync.FullSyncConfig.SizeLimit = fullHistorySizeMB
	wa.Config.HistorySync.FullSyncConfig.StorageQuota = fullHistoryQuotaMB
	// Media the phone no longer has on WhatsApp's servers isn't asked for again in bulk: a normal client only asks
	// when you open it.
	wa.Config.HistorySync.MediaRequests.AutoRequestMedia = false
	// Chats are created once no more of the transfer has arrived for this long. The default of a minute leaves the
	// app empty for a long time after linking; the phone sends its batches within seconds of each other.
	wa.Config.HistorySync.DispatchWait = 10 * time.Second
	if err := wa.Config.PostProcess(); err != nil {
		return bridge.Options{}, err
	}
	return bridge.Options{
		Connector:   wa,
		DBOwner:     DBOwner,
		MaxFileSize: maxFileSize,
		Configure:   configure,
		InitialSync: initialSync,
	}, nil
}

// initialSyncLimit is when to stop saying the transfer is arriving, in case the phone never sends it (the connector
// only creates the chats, and clears its flag, once some of it has arrived).
const initialSyncLimit = 15 * time.Minute

// initialSync reports whether the history transfer from the phone is still arriving: from linking until its chats
// are created.
func initialSync(login *bridgev2.UserLogin) bool {
	meta, ok := login.Metadata.(*waid.UserLoginMetadata)
	return ok && meta.HistorySyncPortalsNeedCreating && time.Since(meta.LoggedInAt.Time) < initialSyncLimit
}

// configure turns on the backfill queue: for WhatsApp it reads the history the phone already transferred, from the
// bridge database, rather than asking the network, and without it the bridge keeps only each chat's latest
// messages and deletes the rest of the transfer.
func configure(cfg *bridgeconfig.BridgeConfig) {
	cfg.Backfill.MaxInitialMessages = 50
	cfg.Backfill.Queue.Enabled = true
	cfg.Backfill.Queue.BatchSize = 100
	// Media in each batch is downloaded from WhatsApp's servers; this keeps that to a steady trickle.
	cfg.Backfill.Queue.BatchDelay = 20
	cfg.Backfill.Queue.MaxBatches = -1
}
