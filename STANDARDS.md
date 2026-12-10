# DevTicketing — Engineering Standards & Architecture

Dokumen aturan resmi untuk project latihan full-stack **DevTicketing** (`Go + Gin + GORM + PostgreSQL` di `backend/`, `SvelteKit 3 + Svelte 5 (runes) + TypeScript + Tailwind v4` di `frontend/`).

---

## 1. Arsitektur Global (BFF Pattern)

```text
Browser  ──▶  SvelteKit Server (:5173, BFF)  ──▶  Go REST API (:8080)  ──▶  PostgreSQL (:5432)
```

- Browser **tidak** berkomunikasi langsung dengan Go API (bebas CORS, URL internal & token aman di server).
- Semua fetch & mutasi ke Go terjadi di `load` / form `actions` pada file `+page.server.ts` / `+layout.server.ts`, lewat client di `src/lib/server/`.

---

## 2. Frontend (`frontend/src/`) — SvelteKit

Referensi: [Svelte docs](https://svelte.dev/docs/svelte), [SvelteKit docs](https://svelte.dev/docs/kit), `eslint-plugin-svelte` recommended rules.

### Struktur Folder

```text
frontend/src/
├── app.html                      # HTML shell, fonts, script tema (anti-flash dark mode)
├── app.d.ts                      # Tipe global App.*
├── env.ts                        # defineEnvVars(): API_BASE_URL (divalidasi Zod)
│
├── routes/                       # THIN ROUTES: load, actions, lalu render komponen
│   ├── layout.css                # Design tokens (:root light/dark) + Tailwind v4 @theme inline
│   ├── +layout.server.ts         # counts per status + /health
│   ├── +layout.svelte            # Sidebar + Topbar + TicketFormDrawer + {@render children()}
│   ├── +page.svelte              # /         → Overview
│   └── tickets/
│       ├── +page.server.ts       # /tickets  → load (filter + ?view=list|board dari URL) + actions create/delete
│       └── +page.svelte
│
└── lib/                          # diimport lewat alias #lib/...
    ├── constants.ts              # TICKET_*_VALUES & TICKET_*_OPTIONS (as const)
    ├── types.ts                  # Domain types (100% sinkron dgn backend/internal/ticket/model.go)
    ├── schemas.ts                # Zod: createTicket, updateTicket, ticketFilter
    ├── format.ts                 # Pure helpers: formatTicketCode, getOptionLabel
    ├── url.ts                    # updateSearch: ubah query string tanpa kehilangan param lain
    ├── theme.ts                  # Light/dark helpers (key harus sama dgn script di app.html)
    ├── server/                   # SERVER-ONLY (dijaga SvelteKit, tidak bisa diimport dari client)
    │   ├── http.ts               # apiRequest (timeout, unwrap { data }), ApiError, checkApiHealth
    │   └── ticket.ts             # Client CRUD /api/v1/tickets
    └── components/
        ├── ui/                   # Design system generik: Button, Field, Input, Textarea, Kbd
        ├── layout/               # Sidebar, Topbar
        └── ticket/               # Komponen domain: TicketFormDrawer
```

### Aturan Wajib Frontend

1. **Dependency satu arah:** `routes/` → `lib/components/<domain>/` → `lib/components/ui/` + `lib/*.ts`.
   - `lib/components/ui/` **dilarang** import apa pun dari domain (`ticket/`, `constants.ts`, `types.ts`) atau `routes/`. Komponen UI tidak boleh tahu kata "Ticket".
2. **Batas server vs client ketat:**
   - Semua `fetch` ke Go API wajib lewat `src/lib/server/*` dan hanya dipanggil dari `load` / `actions` di file `*.server.ts`.
   - **Dilarang** `onMount` / `$effect` + `fetch()` untuk memuat data halaman — selalu gunakan `load`.
   - Environment variable didefinisikan di `src/env.ts` (`defineEnvVars`) dan diimport dari `$app/env/private`. **Dilarang** `process.env` langsung.
3. **Thin routes:** file di `routes/` hanya berisi `load`, `actions`, `<svelte:head>`, dan komposisi komponen. Logika UI besar dipindah ke `lib/components/`.
4. **Wajib pakai generated types `./$types`:** `PageServerLoad`, `LayoutServerLoad`, `Actions`, `PageProps`, `LayoutProps`.
5. **Mutasi pakai form actions + `use:enhance`:**
   - Satu aksi = satu named action (`?/create`, `?/delete`), bukan hidden input `intent`.
   - Input selalu divalidasi ulang di server dengan Zod (`safeParse`), walaupun sudah ada validasi di client.
6. **Error handling berjenjang:**
   - Validasi gagal → `return fail(400, { fieldErrors })` agar form tetap tampil beserta pesan error.
   - Error dari Go API saat mutasi → `return fail(err.status, { error })`.
   - Gagal memuat list → kembalikan `loadError` agar Sidebar/Topbar tetap hidup.
   - Data tidak ditemukan / API mati di halaman detail → `error(404 | 503, message)` dari `@sveltejs/kit`, ditangkap `+error.svelte`.
7. **Svelte 5 runes:**
   - Props: `let { ... }: Props = $props()` dengan `type Props` di atasnya. Teruskan atribut HTML dengan `...restProps`.
   - Nilai turunan pakai `$derived` / `$derived.by` (termasuk _writable derived_ untuk input yang mengikuti URL). **Dilarang** `$state` + `$effect` hanya untuk menyalin nilai.
   - `$effect` hanya untuk sinkronisasi ke dunia luar (DOM API, library pihak ketiga). Baca DOM sekali → `onMount`. Event global → `<svelte:window on...>`.
   - State halaman dari `$app/state` (`page`), bukan `$app/stores`.
   - Komunikasi anak → induk lewat callback props (`onCreateTicket`). `$bindable` hanya untuk nilai dua arah sungguhan (`value` input, `isOpen` dialog).
   - `{#each}` selalu pakai key: `{#each items as item (item.id)}`.
8. **Navigasi & URL state:**
   - Semua `href` & `goto()` dibungkus `resolve()` dari `$app/paths`. Ini aturan lint project (`svelte/no-navigation-without-resolve` dari `eslint-plugin-svelte`), **bukan** kewajiban dari dokumentasi SvelteKit. Manfaatnya: route ter-typecheck (link ke rute yang tidak ada langsung error) dan base path aman.
   - Untuk menentukan halaman aktif bandingkan `page.route.id`, **bukan** hasil `resolve()` (saat SSR base path-nya relatif, misal `./tickets`).
   - Filter & pencarian disimpan di URL search params (`?status=open&type=bug&q=...`) dan di-parse dengan Zod di `load`.
   - Selalu gunakan alias `#lib/...` (dengan ekstensi `.ts`), dilarang relative import `../../`.
9. **Aksesibilitas:** tombol ikon wajib `aria-label`; link aktif pakai `aria-current="page"`; dialog/drawer pakai `role="dialog"` + `aria-modal` + `aria-labelledby`.
10. **Tooling wajib hijau sebelum commit:** `pnpm format`, `pnpm lint`, `pnpm check`.

### Konvensi Penamaan Frontend (Svelte / TypeScript)

| Elemen                        | Konvensi                                                         | Benar                                         | Salah                            |
| ----------------------------- | ---------------------------------------------------------------- | --------------------------------------------- | -------------------------------- |
| **File komponen**             | `PascalCase.svelte`                                              | `TicketFormDrawer.svelte`                     | `ticket-form-drawer.svelte`      |
| **File TS lain**              | `lowercase` / `kebab-case`                                       | `format.ts`, `http.ts`                        | `Format.ts`, `httpClient.ts`     |
| **Type**                      | `PascalCase`                                                     | `TicketStatus`, `ApiError`                    | `ticket_status`                  |
| **Props type**                | `type Props` di dalam komponen                                   | `type Props = { ... }`                        | `interface ButtonProps` terpisah |
| **Function & variable**       | `camelCase`                                                      | `formatTicketCode`, `searchQuery`             | `FormatTicketCode`               |
| **Boolean**                   | awalan `is` / `has` / `can` / `should`                           | `isSubmitting`, `hasError`, `isOpen`          | `loading`, `open`                |
| **Callback props vs handler** | Props: `on...` · Impl: `handle...`                               | `onclick={handleToggleTheme}`                 | `onclick={toggle}`               |
| **Konstanta global**          | `SCREAMING_SNAKE_CASE` + `as const`                              | `TICKET_STATUS_OPTIONS`                       | `statusOptions`                  |
| **Export**                    | Named export di semua file `.ts`; `export default` hanya config  | `export function apiRequest`                  | `export default apiRequest`      |
| **TypeScript**                | Strict, **no `any`** (pakai `unknown`), `import type` untuk tipe | `import type { Ticket } from '#lib/types.ts'` | `data: any`                      |
| **Teks UI**                   | Bahasa Inggris, konsisten                                        | `New ticket`, `All Tickets`                   | campur `Buat Tiket` + `Cancel`   |

---

## 3. Backend (`backend/`) — Go + Gin + GORM

Referensi: `go.dev/doc/modules/layout` + Feature-Based Clean Architecture.

### Struktur Folder

```text
backend/
├── cmd/api/main.go                  # Thin entrypoint: config → DB → AutoMigrate → DI → run Gin
└── internal/
    ├── config/config.go             # Load .env & fail-fast jika wajib kosong
    ├── platform/
    │   ├── database/postgres.go     # GORM + PostgreSQL + connection pool + ping
    │   └── response/response.go     # Standard JSON helper: { "data": ... } / { "error": "..." }
    ├── router/router.go             # Registrasi route Gin (/health, /api/v1/...)
    └── ticket/                      # Feature module (model → repository → service → handler)
```

### 7 Aturan Wajib Backend

1. **Arah dependency 1 arah:** `Handler (Gin)` → `Service (Logic)` → `Repository (GORM)`. `Service` dilarang import `gin` maupun `gorm`.
2. **Dependency Injection lewat constructor (`New...`):** Dilarang global variable (`var DB *gorm.DB`).
3. **Accept Interfaces, Return Concrete Types:** `Service` menerima `Repository` interface agar mudah di-unit-test.
4. **Selalu kirim `ctx context.Context` di parameter pertama** pada `Service` dan `Repository`, lalu oper ke `r.db.WithContext(ctx)`.
5. **Pisahkan DTO Request dari Model DB:** Jangan pernah `ShouldBindJSON` langsung ke entity GORM.
6. **Error Wrapping & Sentinel Errors:** Bungkus error dengan `fmt.Errorf("...: %w", err)` dan cek domain error dengan `errors.Is(err, ErrTicketNotFound)`.
7. **API Versioning & Response Konsisten:** Semua endpoint di `/api/v1/...` menggunakan `response.OK` dan `response.Error`.
