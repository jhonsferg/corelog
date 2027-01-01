# Slack notifications

A CoreLog webhook can post readable messages to a Slack channel. Point the webhook at a Slack
incoming webhook URL and CoreLog sends each subscribed event as a Slack message instead of the usual JSON envelope.
Nothing else changes: webhooks that point to any other URL keep receiving the same body as before.

## How it is detected

CoreLog treats a URL as a Slack endpoint only when all of these hold:

- the scheme is `https`;
- the host is exactly `hooks.slack.com` (letter case does not matter);
- the URL has no user name or password, and no port other than 443.

Look-alike addresses such as `https://hooks.slack.com.example.test/...` or `https://hooks.slack.com@example.test/...`
are ordinary endpoints and receive the CoreLog envelope. The same SSRF checks, timeouts and retries apply to Slack
URLs as to every other webhook.

## Create the Slack incoming webhook

Slack's labels change from time to time, so the names below may differ slightly.

1. Open <https://api.slack.com/apps> and choose **Create New App**, then **From scratch**.
2. Give the app a name (for example `CoreLog`) and pick the workspace.
3. In the app settings open **Incoming Webhooks** and switch it **On**.
4. Choose **Add New Webhook to Workspace**, pick the channel the messages should go to, and allow it.
5. Copy the URL. It has the form `https://hooks.slack.com/services/T.../B.../...`.

The URL is a secret: anyone who has it can post to the channel. Do not paste it into tickets or chats. To revoke it,
remove the webhook in Slack and create a new one.

## Register it in CoreLog

1. Go to **Administración > Organización > Webhooks** (`/admin/organization/webhooks`). Owners and administrators
   can do this; see the [user guide](user-guide.md#webhooks).
2. Create the webhook with the Slack URL as its address, choose the events to post (for example `issue.created`,
   `issue.transitioned` and `comment.created`, or `*` for all), and optionally restrict it to one project.
3. Press **Test**. A message `CoreLog: ping` appears in the channel. If it does not, check the delivery log of the
   webhook: the excerpt holds the response that Slack returned.

Slack does not check CoreLog's signature headers (`X-CoreLog-Signature` and the others). They are still sent, but
Slack ignores them. The webhook secret is only needed by receivers that verify signatures.

## What the messages look like

A transition on an issue reads like this in Slack:

```text
CoreLog: issue.transitioned
CORE-42 Fix the login redirect (status: Done)
Project: Core
By: Ana
Changes:
• status: In progress → Done
```

Every event shows its type. Issue events add the key, summary and status of the issue. Project and actor names
come next when the event has them. Changes are listed after them, up to five. Sprint and version events have no
issue, so they show only the type, the project and the actor.

The message text is built to stay readable and safe:

- `&`, `<` and `>` in names, summaries and values are escaped as Slack requires, so they never become links or
  formatting by accident.
- Each value is cut to 200 characters.
- The whole text is capped at 3000 bytes. When it is cut, it ends with `…`.
- CoreLog does not put links in these messages, because the module does not know the public address of the web
  application. The issue key identifies the item.

## Failures and retries

A Slack response that is not 2xx counts as a failed delivery and is retried on the usual schedule, up to six attempts
in total. Slack's error text, such as `invalid_token` or `channel_not_found`, is stored as the delivery's response
excerpt. Redelivering an event from the delivery log converts it again with the current rules.
