# Security

Adds to the security rules in the base instructions. For apps with sign-in, personal data or public exposure.

- **Routes:** protected by default. A public route is an explicit exception.
- **Sessions:** random IDs, regenerated at sign-in and at any change of privilege, with an expiry. Signing out or changing a password ends them. Cookies are `HttpOnly`, `Secure` and `SameSite`.
- **Passwords:** hashed with argon2id, bcrypt or scrypt. Reset tokens are single-use, short-lived and stored hashed. Sign-in and reset give the same answer whether or not the account exists.
- **Rate limits:** on sign-in, password reset, and anything costly or guessable.
- **CSRF:** nothing changes state on a GET. Cookie-authenticated changes need CSRF protection that the server verifies.
- **Redirects:** only to local paths or an allowlist of hosts. `//host` and `/\host` are not local.
- **File paths:** resolve any path built from input and confirm it stays inside the intended folder.
- **Uploads:** limit the size, check the type by content, generate the filename, and store outside served folders.
- **Outbound requests** to a user-supplied URL: allowlist the hosts, or block private, loopback, link-local and metadata addresses after DNS resolution.
- **Commands:** never build a shell string from input. Pass arguments separately.
- **Comparing secrets:** constant-time comparison. Never disable TLS verification outside tests.
- **Response headers:** an explicit `Content-Type`, `X-Content-Type-Options: nosniff`, a Content Security Policy, and HSTS.
- **Limits:** request body size, timeouts on servers and outbound calls, pagination on every list, bounded work per request.
- **Errors and logs:** clients get a generic message and the detail goes to the log. Logs never hold passwords, tokens, full card numbers or whole request bodies.
- **Personal data:** collect the minimum, and wire every new personal field into deletion and export.
- **New packages:** wait seven days before adopting a new release, unless it fixes a critical bug or a vulnerability that affects the project. Don't allow install scripts you haven't read.
- **Second read:** a change that touches sign-in, access checks, input handling, file paths or outbound requests gets a separate security review before it's done.
