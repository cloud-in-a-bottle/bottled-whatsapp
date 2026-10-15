# bottled-whatsapp

A WhatsApp client as an OpenHost app. It links to your WhatsApp account as a device (like WhatsApp Web) with
[mautrix-whatsapp](https://github.com/mautrix/whatsapp)'s connector, keeps every conversation in a sqlite database on
your server, and puts a web chat UI on top.

## using it

1. **Link.** Choose *Scan a QR code* and scan it from your phone (WhatsApp › Settings › Linked devices › Link a
   device), or *Link with phone number* to get a code to type in on the phone instead. The phone has to stay
   registered to WhatsApp and come online every couple of weeks, or WhatsApp unlinks its devices, this one included.
2. **History.** When linking, this server asks the phone for your whole history: WhatsApp's own one-time transfer
   to a new linked device. The phone decides how much it sends (it seems to stop at about 3 years). Above the chat
   list, the app says it's receiving them; the chats appear 10 seconds after the last batch arrives. Only
   conversations with messages in the transfer become chats. Each chat appears with its latest 50 messages, then the rest fills in from the transfer, newest first, 100 messages per chat every
   20 seconds; that reads what the phone already sent, and downloads the media in it. Media that has expired from
   WhatsApp's servers stays missing: a normal client would ask the phone for it when you open it, and asking for all
   of it at once isn't something a normal client does.
3. **Start a chat.** *New chat* lists people from your chats here, searches your WhatsApp contacts, or takes a phone
   number.
4. **Chat.** Text, photos/videos/files, replies, reactions, edits and deleting work in both directions; read receipts
   and typing indicators show up live. Search covers all stored messages.

If WhatsApp unlinks this device, the app says so and offers to link again; the stored chats are kept and carry on
once you're back in.

## how it works

mautrix-whatsapp is a Matrix bridge built on [mautrix-go's bridgev2](https://pkg.go.dev/maunium.net/go/mautrix/bridgev2),
whose network connector this app uses unmodified as a library.
[bottled-bridge-core](https://github.com/cloud-in-a-bottle/bottled-bridge-core), shared with the Messenger and
Instagram apps, replaces the bridge's Matrix side with a local message store, and has the bridge service and the web
UI; see its README. This repo has what's specific to WhatsApp:

- `internal/whatsapp/`: the connector and its settings (`connector.go`: full history at link time, the backfill
  queue that feeds it in, no bulk media requests) and the UI's branding and help texts (`branding.go`).
- bottled-bridge-core is an ordinary Go module dependency; `just update-core <ref>` moves to a pushed commit.

Everything bridgev2 and the connector keep for themselves (the linked device's keys and session, end-to-end
encryption state, ID mappings, the history transfer while it's fed in, the backfill queue) is in the separate
`bridge` sqlite database. Losing it means linking again. The `main` database and `$OPENHOST_APP_DATA_DIR/attachments`
are the message history itself.

## limitations

- No calls; incoming calls show up as a notice.
- Animated stickers are kept as WhatsApp sends them (Lottie JSON), which the UI shows as a file: converting them
  needs lottieconverter or ffmpeg, which the image doesn't have.
- Status updates (stories) aren't shown.
- Linking a different WhatsApp account keeps the first account's chats in the list.
- **This app is a linked device, so a phone has to stay the primary.** Unlike bottled-signal-client, which registers
  as the primary device and lets phones link to it, this app can only link to a phone running the official
  WhatsApp. If that phone stays offline for about 14 days, WhatsApp unlinks every device, this one included.

### a possible improvement: being the primary

The aim would be to register the account here and link phones to it, as the Signal app does. whatsmeow, the library
under mautrix-whatsapp, only has the linked device's side of pairing (`pair.go`, `pair-code.go`), so this would need
two things that don't exist in usable form:

1. **Registering a phone number.** That goes through the phone apps' private sign-up API: an SMS or voice code, plus
   checks that the request comes from the official app. Unofficial clients that did this, such as yowsup and
   whatsmeow's own experimental mobile mode, were blocked or had their accounts banned quickly; anti-abuse
   systems treat third-party primaries as the main thing to stop. Signal is different: signal-cli registers a
   primary officially, and Signal tolerates it.
2. **Doing the phone's job for linked devices.** That means signing each device's identity with the account key,
   handing out the keys for synced settings and contacts, and sending history to new devices. None of it exists in
   a form we could reuse, and WhatsApp changes it without notice.

The official WhatsApp Business Platform (Cloud API) doesn't fit either. It's for business numbers, and a
conversation can't be started outside the 24-hour window after the other person last wrote without a pre-approved
template.

A workaround is to run the official Android app in an emulator on a server as the primary, and link both this app
and the real phone to it (WhatsApp can link one phone to another). That swaps the phone for an emulator that has to
keep running, and it breaks WhatsApp's terms, so the account could be banned. Revisit this if WhatsApp opens up
registration or a maintained library starts supporting it.

## development

The app is Go. Python is used only for the container tests.

```bash
just setup   # go deps, the test harness, pre-commit hooks, and the playwright chromium browser
just seed    # fill ./dev-data with sample chats, to look at the UI without a WhatsApp account
just run     # run locally on http://localhost:8080 with its data in ./dev-data
just test    # Go tests, then the container tests
just check   # gofmt, go vet, ruff
```

Go builds need `-tags sqlite_fts5` (FTS5 for search); the justfile sets `GOFLAGS` for that.

## license

AGPL-3.0, as it links mautrix-whatsapp (AGPL-3.0).
