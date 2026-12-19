---
name: inertia-frontend
description: Builds Inertia v3, Vue 3, TypeScript, and Mantine Vue frontend pages and forms in a Laravel for Go application. Use when creating or editing files under resources/js/, resources/css/, resources/views/, or wiring Inertia responses and shared props.
---

# Inertia Frontend (Vue + Mantine Vue + TypeScript + Vite Plus)

Consult `<docs>/inertia.md` (via `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`) for Laravel for Go's server-side Inertia integration (rendering, deferred props, flash data, error pages and testing). For client-side Inertia v3 APIs (`@inertiajs/vue3`, `<Form>`, `useForm`, layouts, manual visits), see https://inertiajs.com/docs/v3. Server-side examples there are written in Laravel PHP, so always check the installed `<docs>/inertia.md` for the Go API. For components, see the Mantine Vue docs at https://mantine-vue.dev.

## Layout

- `resources/js/app.ts` — Inertia client entry point. Wraps every page in `MantineProvider` (theme from `resources/js/theme.ts`) and picks each page's layout by its name.
- `resources/js/pages/` — Page components matching `inertia.Render("settings/Profile", ...)` → `resources/js/pages/settings/Profile.vue`.
- `resources/js/layouts/` — `AppLayout` (sidebar shell, or the header shell in `layouts/app/AppHeaderLayout.vue`), `AuthLayout` and the settings layout.
- `resources/js/components/` — Shared components (navigation, user menu, headings, delete account).
- `resources/js/routes/` — Wayfinder-style route helpers. Laravel for Go doesn't generate them, so add a helper with `defineRoute` from `@/lib/route` whenever you add a route in `routes/web.go`.
- `resources/js/pages/Error.vue` — Inertia error page.
- `resources/views/app.html` — Root HTML template. It applies the saved appearance before the page paints.
- `bootstrap/app.go` — `inertia.Middleware` configuration, shared props (`name`, `auth.user`, `sidebarOpen`, `status`) and the error page.

## Backend-to-Frontend Conventions

- Render pages from `web` routes using `inertia.Render("resource/Page", inertia.Props{...})`.
- Pass only the props the page needs (mark secret model fields with `json:"-"`).
- For a toast after a form submission, call `inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "..."})` before redirecting. `resources/js/lib/flashToast.ts` shows it with Mantine notifications.
- Status messages that pages read from their `status` prop come from `r.Session().Flash("status", "...")`.
- Return `web.Redirect(...)`, `web.RedirectRoute(...)` or `web.Back()` after `POST`/`PUT`/`PATCH`/`DELETE` handlers. When validation fails, return `web.Fail(err)` with the error from `r.Validate`, or `web.Invalid(field, message)`.

## Vue, Inertia v3 & Mantine Vue Conventions

- Use `<script setup lang="ts">` and type each page's props with `defineProps<...>()` to match the Go `inertia.Props{...}` payload.
- Set a page's layout props (title, description, breadcrumbs) with `defineOptions({ layout: { ... } })`.
- Use Inertia's `<Link>` for internal links. With Mantine's polymorphic components, pass the typed alias from `@/lib/link`: `<Button :component="Link" :href="dashboard()">`.
- Prefer Inertia's `<Form v-bind="store.form()">` with uncontrolled Mantine inputs (`name`, `:default-value`, `:error="errors.field"`).
- Mantine Vue puts section content in slots (`#leftSection`, `#rightSection`, `#label`) rather than props. Style with Mantine props and CSS modules (`*.module.css`); `postcss-preset-mantine` provides `light-dark()`, `rem()` and the `$mantine-breakpoint-*` variables.
- Read and change the color scheme with `useAppearance()` from `@/composables/useAppearance`, which persists it to `localStorage` and the `appearance` cookie.

## Verification Commands

```sh
npm run types:check   # vue-tsc --noEmit
npm run check         # Vite Plus lint/format check
npm run build         # Production frontend build
```
