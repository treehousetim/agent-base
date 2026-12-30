<!-- require: lang/php-slim lang/javascript-vue area/postgres -->
# Single-page app with a PHP backend

- Layout: the backend is at the repository root, with `public/` as the web root. The front end is in `frontend/`, and Vite builds it into `public/assets/`.
- The API is under `/api` and speaks JSON only. A GET to any other path that isn't a file returns `index.html`.
- Errors: the HTTP status says what kind, and the body is `{"error": {"code": "...", "message": "..."}}`. The front end branches on `code`, never on `message`.
- Sign-in is a session cookie: `HttpOnly`, `Secure`, `SameSite=Lax`. No token is kept in `localStorage` or `sessionStorage`.
- The API refuses a request that changes state when its `Origin` isn't the app's own.
- The client module sends the cookie with every call, and on a 401 sends the user to sign-in.
- Development: the Vite dev server proxies `/api` to PHP, and one command starts both.
- `composer check` also runs `npm run check` in `frontend/`, so one command checks both halves.
- Caching: files with a hash in their name are served `immutable`. `index.html` is served `no-store`, or clients stay on a bundle that no longer exists.
- A release builds the front end from its lockfile and ships the build with the backend. The two are never deployed apart.
