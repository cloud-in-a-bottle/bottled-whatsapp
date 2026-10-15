package whatsapp

import "github.com/cloud-in-a-bottle/bottled-bridge-core/web"

var Branding = web.Branding{
	Title:       "Bottled WhatsApp",
	Network:     "WhatsApp",
	AccentColor: "#1a9e5c",
	LoginIntro: "This server links to your WhatsApp account as a linked device, like WhatsApp Web, and keeps a copy of " +
		"your chats. Your phone needs to stay registered to WhatsApp, and to come online at least every couple of " +
		"weeks, or WhatsApp unlinks its devices.",
	LoginFlows: []web.LoginFlowLabel{
		{ID: "qr", Label: "Scan a QR code",
			Hint: "On your phone, open WhatsApp › Settings › Linked devices › Link a device, and scan the code."},
		{ID: "phone", Label: "Link with phone number",
			Hint: "Enter your phone number to get a code to type in on your phone instead of scanning."},
	},
	HistoryHelp: "When this server is linked, it asks your phone for your whole chat history (WhatsApp's one-time " +
		"transfer to a new linked device; the phone decides how much it sends). The history then fills in here, " +
		"newest first, in batches of 100 messages per chat every 20 seconds. Media that has expired from WhatsApp's " +
		"servers stays missing. After that, everything new arrives live.",
	SyncingText:           "Receiving your chats from your phone… Keep WhatsApp open on it until they appear here.",
	IdentifierLabel:       "Phone number",
	IdentifierPlaceholder: "Phone number, eg +1 555 123 4567",
}
