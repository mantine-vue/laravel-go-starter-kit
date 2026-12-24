# Mantine Vue starter kit for Laravel for Go

A [Laravel for Go](https://laravel.com/go) application with a [Vue 3](https://vuejs.org/) frontend
built on [Inertia](https://inertiajs.com) and [Mantine Vue](https://mantine-vue.dev/). It has the
same pages and app shell as the
[Laravel starter kit](https://github.com/mantine-vue/laravel-starter-kit), with the backend written
in Go.

> [!NOTE]
> Laravel for Go is in beta. This kit targets `go.laravel.com` v0.5.0.

## Features

- Login (throttled, with "remember me"), registration, password reset, email verification and
  password confirmation, in `handlers/`
- Profile, security (password) and appearance settings
- An `AppShell` sidebar layout, or a header layout, plus simple, card and split auth layouts
- Light, dark and system color schemes, stored in `localStorage` and a cookie so the first paint
  matches
- Flash toasts through `@mantine-vue/notifications`, sent with
  `inertia.Flash(r, "toast", ...)`
- SQLite by default, with PostgreSQL one `DATABASE_URL` away
- Feature tests for every flow in `tests/feature`

Laravel for Go doesn't include two-factor authentication or passkeys yet, so this kit leaves them
out.

## Getting started

You need Go 1.27 or later and Node.js 22 or later. The
[Laravel CLI](https://laravel.com/go/docs/installation) is optional: `go run .` runs the same
commands.

```sh
cp .env.example .env
go run . key:generate
go run . migrate --seed
npm install
npm run build
npm run dev
```

`npm run dev` starts the app, a queue worker (password reset and verification emails are queued)
and Vite together. With `MAIL_MAILER=log`, emails are written to the log. The seeder creates
`test@example.com` with the password `password`.

## Where things live

- `routes/web.go` – the routes. `resources/js/routes` holds Wayfinder-style helpers with the same
  paths, written by hand because Laravel for Go doesn't generate them. Keep the two in sync.
- `handlers/` – sessions, registrations, passwords, verification, confirmation and settings
- `bootstrap/app.go` – shared Inertia props (`name`, `auth.user`, `sidebarOpen`, `status`) and the
  cookies the frontend writes in plain text (`appearance`, `sidebar_state`)
- `resources/js` – the Mantine Vue frontend, as in the Laravel starter kit
- `resources/views/app.html` – the root view

## Commands

- `go test ./...` – run the feature tests
- `go vet ./...` and `gofmt -w .` – vet and format the Go code
- `npm run types:check` – check types with `vue-tsc`
- `npm run check` / `npm run check:fix` – lint and check formatting with Vite Plus, or fix them
- `npm run build` – build the production assets

## License

MIT, like the Laravel for Go skeleton it's based on.
