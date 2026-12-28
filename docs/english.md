<h1 align="center"><img src="../site/assets/logo.svg" width="36" height="36" alt=""> DB Bridge</h1>

<p align="center">
  <strong>Let AI query MySQL and PostgreSQL. Keep passwords on your computer.</strong><br>
  Configure a connection once in the desktop app and share it with local MCP clients.
</p>

<p align="center">
  <a href="https://github.com/WJ1020/DB-bridge/releases/latest/download/DB-Bridge-macOS-universal.dmg"><strong>Download for Mac</strong></a> ·
  <a href="https://wj1020.github.io/DB-bridge/?lang=en#preview">Interactive demo</a> ·
  <a href="#english-quick-start">Quick start</a> ·
  <a href="https://github.com/WJ1020/DB-bridge/releases/latest">Releases</a> ·
  <a href="../README.md">简体中文</a>
</p>

<p align="center">
  <a href="https://wj1020.github.io/DB-bridge/?lang=en"><img src="media/connections-en.jpg" width="830" alt="Sample desktop profiles showing an SSH connection, read-only access and a local database with AI access disabled."></a>
</p>

<p align="center">
  <sub>Sample data · <a href="https://wj1020.github.io/DB-bridge/?lang=en">Website</a> · <a href="../LICENSE">MIT License</a></sub>
</p>

The Mac download is **not notarized by Apple**. Check the [source and checksum](#install-on-macos) first. Windows and Linux users can [build from source](#build-from-source).

## What problem does it solve?

When a coding assistant needs your schema, you may find yourself copying table definitions into chat, running its SQL in another window, then pasting the results back. With DB Bridge, the assistant can inspect the schema and run queries through a local MCP server.

Save each database profile once. If a password changes, update it in DB Bridge. Codex, Cursor and other local clients keep the same launch command. Disable a profile to block new requests from every client.

> Example prompt — “In the orders test database, check the columns of the orders table. Count yesterday’s orders by status and return only the totals.”

## Install on macOS

Download the [universal DMG](https://github.com/WJ1020/DB-bridge/releases/latest/download/DB-Bridge-macOS-universal.dmg) and [SHA256SUMS](https://github.com/WJ1020/DB-bridge/releases/latest/download/SHA256SUMS) for Intel or Apple silicon on macOS 12.3 or later. If both files are in Downloads, run `cd ~/Downloads && shasum -a 256 -c SHA256SUMS`. Check for `OK` before continuing.

Open the DMG, drag **DB Bridge** to **Applications**, then eject the disk image and launch the app from Applications. Configure AI clients only after the move.

This release is ad hoc signed and has no Apple notarization. If macOS cannot verify the developer and you have verified and trust the source, follow [Apple’s instructions](https://support.apple.com/en-us/102445) for **Open Anyway** in Privacy & Security. Stop if macOS reports damage or malware, or if the checksum fails.

## English quick start

DB Bridge manages MySQL and PostgreSQL profiles and runs a local MCP server over stdio. Place the app in a stable location before configuring any clients. Choose **English**, **简体中文**, or **System default** in the sidebar. The default follows the system language.

1. Use a dedicated read-only account and name a specific test database. A blank name includes [every accessible database](#database-selection). Test the connection, enable read-only AI access and save.
2. Open **AI clients** and run **Test local MCP**. This checks the six tools without contacting a database.
3. Review and confirm registration for Qwen Code, Codex, Cursor or Claude Desktop (macOS and Windows only). For Doubao Work, DeepSeek Harness or QwenWork, select the client to see the manual setup instructions.
4. Restart your client. In a new chat, ask it to list the shared profiles.

```text
Call list_connections on db_bridge. Show the authorized connections without querying business data.
```

Replace “Orders” with your test profile to check database access.

```text
Run SELECT 1 on the Orders test connection. If multiple databases are available, list them and ask me to choose one first.
```

The service name is `db_bridge`. Use the absolute executable path displayed by the app and the single argument `--mcp`. A local stdio-capable host is required. Cloud chat pages that accept only remote endpoints cannot launch this executable. No model API key is required in DB Bridge.

Passwords stay in the OS credential store. Other connection details and activity metadata are stored locally. **All local clients running the service as this user share enabled profiles**. Results are unmasked and may be sent to the AI provider. Limit access with database grants. Explicitly enabling writes allows immediate INSERT, UPDATE and DELETE without individual confirmation. Turn off AI access on the profile to revoke subsequent calls.

### If the desktop test works but your AI client reports a Keychain error

An AI client can keep an older DB Bridge process running after the application is replaced. Wait for active tasks to finish, then quit the host application completely. For Codex inside ChatGPT, select ChatGPT and press **Command-Q**. For a terminal client, end the old session.

Open the updated DB Bridge from Applications and test the saved connection **from the list**. Entering a password in the editor can skip a Keychain read. Reopen your AI app and verify that its MCP command points to the same installation. Ask it to list connections, then run `SELECT 1` on an authorized test database. Listing connections alone does not test credential access. Check the app identity before approving a [Keychain request](https://support.apple.com/guide/mac-help/kychn002/mac).

### Project information and feedback

Select **View details** in the sidebar to open the [project overview](https://github.com/WJ1020/DB-bridge/blob/main/README.md) in your default browser. **Report an issue** opens a [new GitHub issue](https://github.com/WJ1020/DB-bridge/issues/new) for you to review and submit. No logs or connection details are attached. Issues are public. Leave out hostnames, passwords, private keys and business data.

[Report a bug](https://github.com/WJ1020/DB-bridge/issues/new?template=bug_report.yml) · [Suggest a feature](https://github.com/WJ1020/DB-bridge/issues/new?template=feature_request.yml) · [Contribute](../CONTRIBUTING.md#contributing) · [Third-party notices](../THIRD_PARTY_NOTICES.txt)

## Reach a database through SSH

Turn on **SSH tunnel** for the profiles that need it. Direct connections continue to work alongside them.

1. Enter the SSH jump host and port (usually `22`). Select **Fetch fingerprint**. Verify the server’s SHA256 host key fingerprint through a trusted channel before choosing **Trust verified fingerprint**. Stop if it changes unexpectedly.
2. Enter the SSH username. Choose **Local private key** and browse to the private file, such as `id_ed25519` or a PEM file. Enter its passphrase if encrypted. For password login, choose **Password** and enter the SSH password.
3. Enter the database host as seen from the jump host. For MySQL listening on that same server, use `127.0.0.1` and port `3306`. For a separate PostgreSQL server, use its internal hostname and port, for example `pg.internal.example.org` and `5432`. Keep database TLS enabled with a hostname that matches the certificate.
4. Enter the database credentials, test, allow read-only AI access if needed and save. Restart your AI client after upgrading. Clients continue to use the same connection name.

The private key stays in its original file. The local profile stores its path and the verified fingerprint. Passwords and passphrases go in the OS credential store. Changing SSH settings requires re-entering the relevant credentials. Each request opens its own SSH connection without a local listener or a direct fallback. The SSH account must allow [TCP forwarding](https://man.openbsd.org/sshd_config#AllowTcpForwarding) to the database. This version supports a single jump host. It does not read SSH config aliases or handle interactive authentication.

## Build from source

Install Go 1.26, Node.js 22, npm, Python 3, Make and Bash. On macOS, install Xcode Command Line Tools. From the repository root, run `make check` and then choose `make macos`, `make windows` or `make linux`. See [build prerequisites](build.md) for platform dependencies. Output goes to `dist/`. Default macOS builds use an ad hoc signature and have no Apple notarization.

## Database selection

Enter one database to use it by default, or enter a comma-separated list such as `sales, reports`. Leave the field empty to include **all databases accessible to the account**, including future grants. Quote names that contain commas. Testing checks each listed database or tests catalog discovery for an empty field.

For multiple or unrestricted databases, call `list_databases` first, then pass an explicit `database` to each request. PostgreSQL's `schema` selects a namespace within that database. If PostgreSQL cannot open a default discovery database, pass an accessible `database` to `list_databases`. Enforce isolation through database grants, especially for indirect access through views and functions.
