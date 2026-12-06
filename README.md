<div align="center">

<img src="apps/deck/static/maroid.png" alt="Maroid" width="96" height="96">

<h1>Maroid</h1>

<p><strong>Maroid automates things for you 🤖</strong></p>

<p>
A personal assistant that you host yourself, one plugin for each job.<br>
Talk to it on Telegram, open it on the web, or call it from an MCP client.
</p>

[![Go version](https://img.shields.io/github/go-mod/go-version/abgeo/maroid?filename=apps%2Fhub%2Fgo.mod)](apps/hub/go.mod)
[![License: Sustainable Use](https://img.shields.io/badge/license-Sustainable%20Use%201.0-blue)](LICENSE)

[Plugins](#plugins) ·
[Run it](#run-it) ·
[Development](#development) ·
[Report a bug](https://github.com/abgeo/maroid/issues)

</div>

## Why

Small tasks pile up: pay a bill, water a plant, log a refuel, start a parking session,
answer how your day went. Each one lives in its own app with its own account. Maroid
does them for you from one place. It signs in to each service, reads the numbers, acts
when you ask, and tells you when something needs attention.

- **Plugins.** Each job is a plugin. The hub loads the plugins that you build.
- **Personal and shared.** Some plugins keep your own data, such as check-ins or a
  pension. Others serve a household through a shared workspace, such as the bills.
- **Your server.** Maroid runs on your own machine or cluster. Your data stays there.

## How it works

| Part                    | What it does                                                                |
| ----------------------- | --------------------------------------------------------------------------- |
| Hub (`apps/hub`)        | The Go process. It loads each plugin as a shared object and serves the API. |
| Deck (`apps/deck`)      | The web application, in SvelteKit. Each plugin adds its own pages.          |
| Gate (`apps/gate`)      | The sign-in pages. Dex is the identity provider.                            |
| Plugins (`plugins/*`)   | One service each. A plugin builds to a `.so` file.                          |
| Libraries (`libs/*`)    | The code that the hub and the plugins share.                                |
| Firmware (`firmware/*`) | The code of a device, for example the sensor node of Jasmine.               |

The hub stores its data in PostgreSQL, its secrets in OpenBao, and its files in an S3
store. Devices talk to it over MQTT.

## Plugins

| Plugin                                               | Does                                                                 |
| ---------------------------------------------------- | -------------------------------------------------------------------- |
| [`drivvo`](plugins/drivvo/README.md)                 | Vehicles, refuels, maintenance, and costs from Drivvo.               |
| [`gwp`](plugins/gwp/README.md)                       | Water bills and usage from Georgian Water and Power.                 |
| [`jasmine`](plugins/jasmine/README.md)               | Plants, their environments, and their care.                          |
| [`magti`](plugins/magti/README.md)                   | Mobile and home line balances and traffic from Magti.                |
| [`parking`](plugins/parking/README.md)               | Start and stop a parking session in Tbilisi, and check the balance.  |
| [`pensions`](plugins/pensions/README.md)             | Contributions, asset value, and portfolios from the pension service. |
| [`pulse`](plugins/pulse/README.md)                   | Check-ins that ask about your day on Telegram, and their values.     |
| [`tbilisi-energy`](plugins/tbilisi-energy/README.md) | Gas bills and usage from Tbilisi Energy.                             |
| [`telasi`](plugins/telasi/README.md)                 | Electricity bills and usage from Telasi.                             |
| [`telmico`](plugins/telmico/README.md)               | Electricity bills and usage from Telmico.                            |

## Run it

You need Docker, Go (the version in [`go.work.example`](go.work.example)), Node
(the version in [`.nvmrc`](.nvmrc)), pnpm, and [mkcert](https://github.com/FiloSottile/mkcert).

1. Prepare the workspace and the certificates:

   ```sh
   cp go.work.example go.work
   cp .env.example .env            # then set OPENBAO_SEAL_KEY
   cp config.example.yaml config.yaml
   .docker/traefik/certs.sh
   .docker/dex/certs.sh
   pnpm install
   ```

2. Start the services: PostgreSQL, Dex, OpenBao, EMQX, RustFS, and Traefik.

   ```sh
   docker compose up -d
   ```

3. Fill in the three empty values of `config.yaml`: the AppRole of OpenBao (the comment
   above `openbao` gives the commands) and the token of your Telegram bot. An
   environment variable with the prefix `MAROID_` overrides a value of the file.

4. Build the plugins, run the migrations, and start the hub and the deck:

   ```sh
   pnpm deck:plugins:build
   pnpm hub:plugin:build <name>     # once for each plugin
   go run ./apps/hub/cmd migrate up --target all
   pnpm hub:serve
   pnpm deck:dev
   ```

5. Open <https://maroid.localhost>.

To reach the hub from Telegram, set `NGROK_AUTHTOKEN`, `NGROK_DOMAIN`, and
`COMPOSE_PROFILES=tunnel` in `.env`.

## Development

Maroid follows spec driven development. The code comes from the documents in
[`specs/`](specs/README.md). Read that guide before you open a pull request.

| Command                                         | Use                                 |
| ----------------------------------------------- | ----------------------------------- |
| `pnpm hub:serve`                                | Start the hub HTTP server.          |
| `pnpm hub:worker`                               | Start the background worker.        |
| `pnpm deck:dev`                                 | Start the deck in development mode. |
| `go run ./apps/hub/cmd migrate up --target all` | Run every migration.                |
| `pnpm format`                                   | Format the files with Prettier.     |

[`build-release.md`](specs/guidelines/build-release.md) gives the lint and the build
command for each part.

## Contributing

Bug reports and ideas are welcome in [issues](https://github.com/abgeo/maroid/issues).
A new plugin or a new feature starts as a requirements document, so open an issue first.
Read the [contributing guide](.github/CONTRIBUTING.md) before you open a pull request.

## Security

To report a vulnerability, follow the [security policy](.github/SECURITY.md). Please
don't open a public issue.

## Disclaimer

Maroid is not an official client of any service it reads. It is not affiliated with
any utility, bank, telecom operator, city service, or app that a plugin talks to. A
service can change its site at any time and break a plugin.

## Author

Made with ❤️ in Georgia by [Temuri Takalandze (ABGEO)](https://www.abgeo.dev).

## License

Maroid is source available under the [Sustainable Use License 1.0](LICENSE). It is
not open source.

- You may use and change Maroid for yourself, your household, or the internal work of
  your company.
- You may share Maroid, or host it for other people, only free of charge and for a
  noncommercial purpose.
- You may write a plugin and keep it private.
- You may not sell Maroid, a plugin, an account, or hosting, and you may not add
  billing to offer Maroid to paying customers.
