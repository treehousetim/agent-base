# PHP with Slim

## Composer

- PHP and Composer run in the project's container, never on the host.
- Composer runs everything. `composer check` is a script that runs the formatter, static analysis, the tests, `composer validate --strict` and `composer audit`. `composer test` runs the tests alone, and `composer migrate` runs `phinx migrate`.
- Packages: `slim/slim`, `slim/psr7`, `php-di/php-di`, `php-di/slim-bridge` and `robmorgan/phinx`. For development: `pestphp/pest`, `pestphp/pest-plugin-arch`, `phpstan/phpstan` and `friendsofphp/php-cs-fixer`.
- Adding a package: `composer require vendor/name`, with `--dev` for a tool. Never edit the `require` lists in `composer.json` by hand.
- `composer.json`: `require.php` names the PHP version, `config.platform.php` matches production, `config.sort-packages` is on, and `config.allow-plugins` lists only plugins in the lock file.
- Production installs with `composer install --no-dev --optimize-autoloader`.
- Autoloading: PSR-4 from `composer.json`, one class per file, no `require` of a project file outside the entry point. Code style is PSR-12.

## Language

- `declare(strict_types=1);` in every file. Type every parameter, return and property. Avoid `mixed`.
- PHPStan: a new project runs it at `level: max`. In an existing project, tell the person they may want to tune the level, and leave the choice to them.
- Use `readonly` properties, enums instead of string constants, `match` instead of `switch`, constructor promotion, `DateTimeImmutable` in UTC, and `mb_*` functions for user text.
- Compare with `===` and `!==`, and `in_array($x, $list, true)`. Don't rely on truthiness: `"0"`, `""` and `[]` are all falsy.
- Throw specific exceptions. Never use `@` to suppress, and never catch `\Throwable` just to ignore it. Turn warnings into exceptions, and keep `display_errors` off in production.
- Exact decimals use `bcmath` on strings, never floats. Database aggregates arrive as strings.
- Read `$_ENV` and `getenv()` only where config is loaded, and pass values inward. Use `JSON_THROW_ON_ERROR` with `json_encode` and `json_decode`.

## Slim

- One bootstrap function builds the container and the app, adds middleware and then routes, and returns the `Slim\App`. `public/index.php` and the tests both call it.
- Call `addBodyParsingMiddleware()`, `addRoutingMiddleware()` and `addErrorMiddleware()`. `displayErrorDetails` is false in production. Your own middleware are PSR-15 classes.
- A handler is a class resolved from the container. It parses the request, calls a service, and writes the response. No SQL and no business rules in one.
- Services never reference `Slim\`, PSR-7 or PSR-15 types, and never read `$_GET`, `$_POST`, `$_COOKIE`, `$_FILES` or `$_SERVER`.
- List every service in a container definitions file. No autowiring.
- Group routes with `$app->group()` and attach the auth middleware to the group, so a route is protected unless it is declared outside it.
- JSON responses go through one helper that sets `Content-Type`. Every error has the same shape.

## Database

- PostgreSQL through PDO (`pdo_pgsql`), with prepared statements, `ERRMODE_EXCEPTION`, `FETCH_ASSOC`, and `EMULATE_PREPARES` and `STRINGIFY_FETCHES` off. No ORM.
- `phinx.php` reads its settings from the environment and defines `development`, `testing` and `production`. `testing` never points at another environment's database.
- Create a migration with `phinx create LongDescription`. Never edit one that has run: add a new one.
- Reference data, such as lookup rows, is inserted by migrations. Seeds are local fixtures, and the deploy doesn't run them.
- Expand in one release and contract in the next. Add columns and tables; rename or drop them only in a later release, because the previous code runs against the new schema until PHP restarts.

## Tests

- Pest. `tests/Feature` goes through the app, `tests/Unit` tests a class alone, and `tests/Arch` holds rules about the code.
- A feature test builds the app with the bootstrap function and sends it a request object. No HTTP server.
- Tests use a real PostgreSQL test database, with the schema built by `phinx migrate -e testing` once per run. No mocked database and no SQLite stand-in.
- Every route has a feature test that asserts the status and the response body, and for a protected route the signed-out and wrong-permission responses.
- Arch tests, with `arch()`: services depend on no framework or PSR HTTP type, every class declares `strict_types`, and nothing calls `dd`, `dump`, `var_dump`, `print_r`, `die` or `exit`.
- An interface to an outside service is bound to a fake in tests, and the fake throws on a call the test didn't set up.
- `phpunit.xml` sets `failOnWarning`, `failOnNotice` and `failOnRisky`. Coverage is `pest --coverage --min=<percent>` with `pcov`, run by `composer check`.

## Security

- `password_hash` and `password_verify` for passwords, `random_bytes` or `random_int` for tokens, `hash_equals` to compare secrets.
- Never `unserialize`, `eval`, `extract` or `include` anything that came from input.
- Uploads: check the type with `finfo`, generate the filename, and store outside the web root.
- Sessions: `session.use_strict_mode` on, regenerate the ID at sign-in, and set cookies `HttpOnly`, `Secure` and `SameSite`.
- HTML output is escaped with `htmlspecialchars($v, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8')`.

## Watch for

- `strpos()` results tested without `=== false`, and `empty("0")` being true.
- `strtotime('2026-02-31')` succeeds and becomes 3 March. Parse a date from input with `DateTimeImmutable::createFromFormat('!Y-m-d', $value)` and check it formats back to what arrived.
- A reference left behind by `foreach ($a as &$v)`.
- Slim middleware runs last-added first.
- `$request->getParsedBody()` is null unless the body-parsing middleware is added.
- PSR-7 objects are immutable: `withHeader()` and `withStatus()` return a new object that you must use.
- An attribute in `phpunit.xml` that its schema doesn't have: PHPUnit drops the whole element and the run stays green.
- `<report>` elements in `phpunit.xml` turn coverage on for every run, and a run with no coverage driver stops before any test.
- A migration that decides to do nothing is still recorded as run, and migrating again won't retry it.
- OPcache with `validate_timestamps=0` serving the old code until PHP restarts.
