# Deployment

The server pulls releases. Nothing outside it holds a key to it.

- A release is a GitHub release. CI builds one archive for it, holding everything needed to run (built front end, production dependencies) and attaches it with a SHA-256 file. The server never builds or installs dependencies.
- Layout on the server, under one app folder:
  - `releases/<version>/`: one folder per release, never changed after it is unpacked.
  - `shared/`: what outlives a release, such as config, uploads and logs, linked into each release.
  - `current`: a symlink to the live release. The web server and the service run from it.
- Code never writes anything it needs to keep inside a release folder: it is gone at the next deploy. Uploads and other kept files go in `shared/` or object storage.
- Publishing a release deploys production, so a person publishes it. An agent never creates a tag or a release.
- A deploy script in the repository does the work. A systemd timer runs it every minute as a user that owns the app folder and nothing else.
- Each run, in order:
  1. Take a lock with `flock`, and exit if another run holds it.
  2. Ask GitHub for the latest release, sending `If-None-Match` with the last `ETag`. Exit when nothing changed, when the release is a draft or prerelease, when its version isn't newer than `current`, when its author isn't on the allowed list, or when it is listed in `shared/failed`.
  3. Accept the archive and its checksum only when `uploader.login` is `github-actions[bot]`: a checksum on the same release proves the file is whole, not where it came from. Download, verify, and unpack into `releases/<version>/`. A release with no accepted archive waits, and raises an alert after 20 minutes.
  4. Back up the database, then run the new release's migrations.
  5. Run the new release's own health check, before it serves anything.
  6. Switch: `ln -s releases/<version> current.new`, then `mv -T current.new current`. The rename is atomic.
  7. Reload the service so that requests in flight finish (for php-fpm, `process_control_timeout` above 0), check the live health route, and confirm that background jobs restarted from `current`.
- If a step fails before the switch, stop and leave `current` alone. If the live check fails after it, point `current` back at the previous release the same way, restart, and add the version to `shared/failed` so it isn't tried again.
- Migrations only add until the next release: the old code runs against the new schema until the switch, and again after a rollback. A rollback never reverses a migration.
- A passing health route isn't proof. After each deploy, read the site's own error and access logs for 5xx responses and resets at the switch, and for app errors over the next 15 minutes.
- Before publishing a release that changes how config is read, load the live config under the old and the new code on the server and compare key names and value hashes. Never print a value. Data a release depends on is copied and verified before it is published.
- Deploying by hand is one command that takes a version and skips the checks in step 2. It is how a rollback is done.
- Change the deploy script by writing a new file, checking its syntax, and renaming it over the old one. The timer may be running it.
- Keep the five newest releases and delete the rest.
- The GitHub token can read releases of this repository and nothing else. It lives in `shared/`, readable only by the deploy user.
- Every run that does something writes the version, each step's result and the time to a log.
- Tests cover the script: nothing new, a bad checksum, a failed migration, a failed health check and its rollback, and two runs at once.
