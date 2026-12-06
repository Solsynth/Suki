---
title: Postal
description: Solar Network mail (ElecPostal)
outline: false
---

# Postal

**Postal** is the Solar Network mail product. Its backend is **ElecPostal**, a full mail service with mailboxes, JMAP/IMAP/POP3/SMTP, spam and sender authentication, custom domains and quota. It powers the Mail tab in SolWatt, `termian mail`, and the webmail console.

Gateway prefix: `https://api.solian.app/postal`

## Mailboxes

Every mailbox belongs to a workspace; personal mail is delivered to the account's individual workspace. Plans limit how many mailboxes and custom domains a workspace can have (Free 1 / Pro 3 / Enterprise 10 mailboxes; Free 0 / Pro 1 / Enterprise 3 domains).

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/mailboxes` | List mailboxes (`workspace_id`) |
| `POST` | `/mailboxes` | Create a mailbox |
| `POST` | `/mailboxes/:id/read-all` | Mark a mailbox read |
| `GET` | `/mailboxes/:id/emails` | Emails in a mailbox |
| `GET` | `/mailboxes/:id/threads` | Threads in a mailbox |
| `GET` | `/mailboxes/:id/stats` | Mailbox statistics |
| `GET` | `/mailboxes/:id/quota` | Quota usage |
| `DELETE` | `/mailboxes/:id/trash` | Empty the trash |

## Messages

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/emails` | Account-wide email list |
| `GET` | `/emails/:id` | Email detail, including SPF/DKIM/DMARC and spam verdict |
| `POST` | `/emails` | Send an email |
| `GET` | `/emails/:id/eml` | Download the raw `.eml` |
| `GET` | `/emails/:id/attachments/:attachmentID` | Download an attachment |
| `POST` | `/emails/:id/resend` | Resend |
| `DELETE` | `/emails/:id` / `/permanent` | Trash or permanently delete |
| `POST` | `/emails/:id/read`, `/unread`, `/star`, `/unstar` | Flags |
| `POST` | `/emails/:id/move`, `/spam`, `/not-spam` | Organize |
| `GET` | `/threads`, `/threads/:id` | Conversation view |

Folders use a fixed six-folder namespace: `INBOX`, `Sent`, `Drafts`, `Spam`, `Trash`, `Archive`. Labels are keywords shared across IMAP, JMAP and the REST API.

## Addresses and rules

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST`/`DELETE` | `/aliases` (under a mailbox) | Send-from aliases |
| `GET`/`POST`/`DELETE` | `/forwarding` (under a mailbox) | Per-alias forwarding |
| `GET`/`POST`/`DELETE` | `/blocklist` | Blocked senders |
| `GET`/`POST`/`DELETE` | `/labels` | Labels |
| `GET`/`POST` | `/custom-domains` | Custom sending domains (SES) |
| `POST` | `/custom-domains/:id/refresh` | Re-check DNS |
| `POST` | `/import` | Import `.eml`/`.mbox` |
| `GET`/`PATCH` | `/settings/notifications` | Mail notification settings |

Custom domains store verification and DKIM status, MAIL FROM configuration, DNS records and validation state. Secrets are never stored; AWS credentials come from the SDK chain.

## Protocols

| Protocol | Endpoint |
|----------|----------|
| JMAP session | `GET /.well-known/jmap`, `GET /jmap/session` |
| JMAP API | `POST /jmap/api` |
| JMAP blobs | `POST /jmap/upload/:accountId`, `GET /jmap/download/:accountId/:blobId/:name` |
| IMAP | `:143` (STARTTLS) or `:993` (implicit TLS) |
| POP3 | `:110` (STARTTLS) or `:995` (implicit TLS) |
| SMTP submission | `:587` (STARTTLS) or `:465` (implicit TLS) |
| SMTP MX | `:25` |

JMAP supports `Mailbox/get`, `Email/get|query|set|copy|import|parse`, `Thread/get`, `SearchSnippet/get` and `EmailSubmission/*`. IMAP advertises `UIDPLUS` and RFC 6154 special-use folders; POP3 advertises `UIDL`, `TOP` and `SASL PLAIN`.

## App passwords

`POST /api/credentials` creates a scoped password for one mailbox and the `smtp`, `imap` and `pop3` protocols. The secret is shown once and stored as a bcrypt hash. Creating or deleting a credential requires sudo elevation; app passwords do not work for HTTP APIs or another mailbox.

## Spam and sender authentication

- SPF, DKIM and DMARC are verified at DATA time with a 2-second budget and DNS caching.
- A weighted spam scorer checks authentication failures, spoofing, phishing phrases, URL mismatches, dangerous attachments, Bayes tokens and more.
- Mail is **never rejected at SMTP**: messages above the threshold are filed to Spam and get `X-Spam`/`X-Phishing` headers.
- A DMARC `p=reject` domain with neither SPF nor DKIM alignment is filed to Spam regardless of score.

The API exposes the verdict per email as `authentication: { spf, dkim, dmarc, score, phishing, phishing_reason, symbols, warnings }`.

## Quota and retention

Postal counts message text, headers, recipients and manifest metadata; attachment bytes belong to Drive and are reported separately. Valve aggregates both into the workspace storage snapshot. When the shared limit is exceeded, the oldest messages are archived and their metadata is permanently removed after 30 days.

## AI summaries

When Persona is configured, incoming mail can be summarized on the server and the summary is stored on the message and used as a list preview. It is opt-in and metered by Persona billing.

## Events and notifications

- `mail.created` and `mail.deleted` are published over the websocket gateway under the `dev.solsynth.solarwatt` namespace.
- New Inbox mail sends a push notification through Ring/Metoer; Spam does not notify.

## Auth, ports and routing

- Bearer tokens and sudo are validated by Stargate.
- HTTP `:8080`, gRPC `:9090`, plus the SMTP/IMAP/POP3 listeners.
- The gateway maps `/postal/...` to `/api/...`. JMAP routes live outside `/api`, so exposing them through Blade requires explicit `[[routes]]` entries or direct access.
