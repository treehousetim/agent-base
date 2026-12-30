<!-- require: lang/go lang/javascript-vue area/postgres -->
# Single-page app with a Go backend

- Layout: the Go module is at the repository root. The front end is in `frontend/`, and Vite builds it into `frontend/dist/`.
- The binary carries the built front end: `//go:embed` on `frontend/dist`, served with `http.FileServerFS`. One file deploys.
- The API is under `/api/` on `http.ServeMux` and speaks JSON only. A GET to any other path that isn't a file returns `index.html`.
- Errors: the HTTP status says what kind, and the body is `{"error": {"code": "...", "message": "..."}}`. The front end branches on `code`, never on `message`.
- Sign-in is a session cookie: `HttpOnly`, `Secure`, `SameSite=Lax`. No token is kept in `localStorage` or `sessionStorage`.
- Requests that change state pass through `http.CrossOriginProtection`.
- The client module sends the cookie with every call, and on a 401 sends the user to sign-in.
- Database: `pgx` through `database/sql`, with SQL written by hand in store types. No ORM.
- Development: the Vite dev server proxies `/api` to the Go server, and one command starts both.
- The project's check command also runs `npm run check` in `frontend/`, so one command checks both halves.
- Caching: files with a hash in their name are served `immutable`. `index.html` is served `no-store`, or clients stay on a bundle that no longer exists.
