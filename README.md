# Automatio for Dagger

A [Dagger](https://dagger.io) module that gives a task to an [Automatio](https://automatio.ai) AI agent from a pipeline. The agent can search the web and read pages, and answers with text. The module can also search the web, read one page or take a screenshot without an agent.

You need Dagger 1.0 or newer and an API key with **Agent runs** switched on: make one at [automatio.ai/integrations](https://automatio.ai/integrations?tab=api-keys). An account is free to start.

```sh
export AUTOMATIO_API_KEY=...
MODULE=github.com/automatio-co/dagger-automatio@v1.0.0

# Explain a failed test log and keep the answer
dagger -m $MODULE api call --api-key env://AUTOMATIO_API_KEY \
  run --goal "Explain why these tests failed and name the most likely cause" --input ./test.log \
  --output explanation.md

# Read the release notes behind an update
dagger -m $MODULE api call --api-key env://AUTOMATIO_API_KEY \
  run --goal "What breaks between Next.js 15 and 16? List it with links."

# Search, read, take a picture
dagger -m $MODULE api call --api-key env://AUTOMATIO_API_KEY search --query "postgres connection pooling"
dagger -m $MODULE api call --api-key env://AUTOMATIO_API_KEY read --url https://example.com
dagger -m $MODULE api call --api-key env://AUTOMATIO_API_KEY \
  screenshot --url https://example.com --full-page --output page.png
```

## Functions

| Function | Arguments | Returns |
|---|---|---|
| `run` | `goal`, `input` (a file for the goal), `wait-minutes` (15), `model` | the answer as text |
| `search` | `query` | titles, addresses and short previews |
| `read` | `url` | the text of the page as Markdown |
| `screenshot` | `url`, `device` (desktop, tablet, mobile), `full-page` | a PNG file |
| `container` | | an Alpine container with the [automatio](https://github.com/automatio-co/cli) command and the key |

## Good to know

- The goal and the input file are sent to `automatio.ai`. Leave secrets out of them. [Privacy policy](https://automatio.ai/privacy)
- Goal and file together hold at most 25,000 characters. Cut a long log first, for example with `tail -n 200`.
- Every call uses credits of your account, and an answer is never taken from an earlier run's cache.
- When `wait-minutes` is over, the call fails, but the task goes on in your account.
- The answers are written by an AI and can be wrong or incomplete.
- The key is a Dagger secret, so Dagger keeps it out of logs and caches.

Help: [open an issue](https://github.com/automatio-co/dagger-automatio/issues) or write to support@automatio.ai. MIT license.
