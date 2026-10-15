package whatsapp

import (
	"strings"

	"github.com/cloud-in-a-bottle/bottled-bridge-core/web"
)

// Messaging describes WhatsApp to apps using the messaging service. People's remote IDs are the user part of their
// JID: their phone number, unless it's hidden ("lid-..."), a bot ("bot-...").
var Messaging = web.MessagingOptions{
	Network: "whatsapp",
	Phone: func(remoteID string) string {
		if remoteID == "" || strings.Trim(remoteID, "0123456789") != "" {
			return ""
		}
		return "+" + remoteID
	},
	StartsChatsByPhone: true,
	DeliveryReceipts:   true,
}
