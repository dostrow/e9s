# e9s - ElasticMS The Elastic Management System

An interactive terminal UI for managing AWS infrastructure from a single tool. Browse and operate on ECS, EC2, ECR, RDS, CloudWatch Logs, CloudWatch Alarms, SSM Parameter Store, Secrets Manager, S3, Lambda, DynamoDB, SQS, CodeBuild, Route53, and OpenTofu/Terraform workspaces.

Inspired by [k9s](https://k9scli.io/) for Kubernetes. Built in Go with [bubbletea](https://github.com/charmbracelet/bubbletea) and [lipgloss](https://github.com/charmbracelet/lipgloss). Colors adapt to your terminal's color scheme via ANSI color indices.

## Features

- **Full-screen framed UI** with bordered layout, scrollbar, info bar, and mode label
- **Mode switcher** — press `` ` `` to pick a module, or `ctrl+p` to go to a module, saved bookmark, or loaded resource (its first row reopens the current mode's entry picker)
- **Command palette and help** — press `:` or `?` to see every command available in the current view with its shortcut, fuzzy-search them, or jump to any module; destructive commands are flagged and still confirm before running
- **Region switching** — `ctrl+r` to change AWS region on the fly
- **Config hot-reload** — edit `~/.config/e9s/config.yaml` (or `ctrl+e` to open in `$EDITOR`) and changes apply automatically
- **Saved bookmarks** — save frequently used paths, filters, queries, and multi-group selections with `W`
- **Terminal-adaptive colors** — uses ANSI indices 0–15 so colors match your terminal theme
- **External-action plugins** — trusted manifests add organization-specific, form-driven commands without coupling their workflows to e9s

## Modules

e9s is organized into modules accessible via the mode switcher (`` ` ``). Modules can be individually enabled or disabled in the config file.

Configured external-action plugins appear as the `Plugins`/`PLUG` module in
the TUI and as friendly-name expanders beneath the GUI's `PLUGINS` heading.

### ECS

Navigate clusters → services → tasks → containers. Force new deployments, scale services, stop tasks, view deployment rollout progress, inspect service events, and monitor CPU/memory metrics with CloudWatch alarm status.

- **ECS Exec** — shell into running containers via Session Manager Plugin
- **Environment Variables** — view resolved env vars including SSM/Secrets Manager references with source labels and ARN toggle
- **Task Definition Diff** — compare task definitions between deployments
- **Standalone Tasks** — browse non-service tasks (Lambda-launched workers, one-off jobs)
- **Log Streaming** — tail CloudWatch logs per task, container, or entire service

### EC2 (EC2i)

Browse EC2 instances with name, state (color-coded), type, availability zone, private IP, and age. Filter by name, instance ID, IP, type, or state. Running instances sort first.

- **Instance Detail** — full metadata, networking (private/public IP, VPC, subnet), IAM role, AMI, key name, architecture
- **Security Groups** — inbound and outbound rules table with protocol, ports, and source/destination
- **EBS Volumes** — attached volumes with size, type, and state
- **Tags** — all instance tags
- **SSM Session** — shell into a running instance via Session Manager Plugin (`e`)
- **Console Output** — view the instance's serial console log for debugging boot issues (`c`)
- **State Management** — start (`S`), stop (`X`), reboot (`r`), and terminate (`T`) with confirmation

### CloudWatch Logs (CWL)

Browse log groups (by prefix or substring search), drill into log streams, and interact with logs.

- **Live Tail** — stream logs at the group or stream level with follow mode, search highlighting, and `n`/`N` match navigation
- **Log Search** — search across a time range (relative presets or custom UTC timestamps) using CloudWatch filter syntax; plain text is auto-quoted for literal matching
- **Multi-Group Search** — select multiple log groups with `space`, search across all of them, and save the selection for future use
- **Backward/Forward Fetch** — press `[`/`]` to load older or newer log chunks
- **Quiet-stream fallback** — peeks and follows start with the prior 15 minutes; when that window is empty, the newest 10 lines are shown and become the scrollback/follow anchor
- **Timestamp Modes** — cycle through relative, local, and UTC timestamps with `t`
- **Copy/Edit** — copy log buffer to clipboard (`y`) or open in `$EDITOR` (`o`)
- **Save to File** — export the current log buffer with `w`
- **Save/Delete Log Paths** — bookmark frequently used log groups, streams, and multi-group selections

### CloudWatch Alarms (CWA)

Browse all CloudWatch metric alarms with color-coded state (OK, ALARM, INSUFFICIENT_DATA). Filter by state on entry, filter by name/metric/namespace in the list.

- **Alarm Detail** — view configuration, dimensions, actions, and recent history
- **Toggle Actions** — enable or disable alarm actions with `a`
- **Set State** — manually set alarm state for testing with `S`
- **Timestamps** — toggle between local and UTC with `t`

### SSM Parameter Store

Browse SSM parameters by path prefix. View values (with decryption for SecureString), edit parameters with confirmation, and save prefixes for quick access.

### Secrets Manager

Browse secrets by name filter (true substring matching). View secret values as pretty-printed JSON with syntax coloring, inspect tags, and edit values with confirmation. Save filters for quick access.

### S3

Browse S3 buckets (search by name), navigate object keys as a file browser with folder-level navigation. View object metadata and tags, download individual objects or recursively download entire prefixes. Configurable default save directory.

### Lambda

Browse Lambda functions with runtime, state, memory, and timeout info. View environment variables with SSM/Secrets Manager resolution (same as ECS), tail CloudWatch logs, and search logs with the full CW Logs search flow. ZIP deployments can be edited and uploaded with confirmation; container-image functions remain read-only.

### DynamoDB

Browse DynamoDB tables, scan items with pagination (press `]` to load more), and drill into item details.

- **Filter Scan** — filter by attribute with operators (=, <>, contains, begins_with, etc.)
- **PartiQL** — run arbitrary PartiQL queries with saved query support
- **Edit Fields** — edit individual field values via `$EDITOR` with type inference
  and a conditional write that detects concurrent changes
- **Clone Items** — clone and modify items via `$EDITOR`; same or existing keys
  are rejected instead of replacing an item

### SQS

Browse SQS queues (substring search), view queue stats and configuration, poll for messages, and inspect message details.

- **Send Messages** — compose messages via `$EDITOR` with FIFO support (group ID, deduplication ID)
- **Clone & Send** — clone an existing message for re-sending
- **DLQ Navigation** — jump to the dead letter queue from a queue's detail view
- **Delete Messages** — delete individual messages with confirmation

### CodeBuild

Browse CodeBuild projects, view build history per project, and inspect build details.

- **Build Detail** — view phases with durations and error contexts, source info, environment variables, and log location
- **View Logs** — open the build's CloudWatch log stream in the log viewer (full history for completed builds, follow mode for in-progress)
- **Search Logs** — server-side search across the full build log with `s`
- **Start Build** — trigger a new build with `b` (with confirmation)
- **Stop Build** — stop an in-progress build with `x`

### ECR

Browse ECR repositories, view images with vulnerability scan summaries, and drill into scan findings.

- **Repository List** — name, scan-on-push status, tag mutability, encryption type. Filterable.
- **Image List** — tags, digest, push date, size, scan status, vulnerability summary (C:2 H:5 M:12 format, color-coded). Newest first.
- **Scan Findings** — severity (color-coded CRITICAL/HIGH/MEDIUM/LOW), CVE ID, package, version, description. Sorted by severity.
- **Start Scan** — trigger on-demand image scan with `s`
- **Copy URI** — copy full image URI to clipboard with `y`
- **Delete Image** — remove by digest with `x` (with confirmation)

### RDS

Browse RDS DB clusters and instances with engine, status, role, availability zone, endpoints, and membership. Clusters is the default landing view. The GUI exposes separate Clusters and Instances sub-items; in the TUI, press `tab` to switch between them. Activating a cluster drills into its member instances.

- **Instance Detail** — full metadata: engine version, class, AZ, Multi-AZ, created date, CA certificate
- **Network** — endpoint with port, VPC, subnet group, and security groups
- **Storage** — allocated storage (GiB), storage type, encryption, and deletion protection status
- **Backup & Maintenance** — backup retention period, backup window, latest restorable time, maintenance window, parameter groups, and replica source
- **CloudWatch Metrics** — selectable 15-minute through 30-day histories for CPU, connections, memory, storage, IOPS, latency, throughput, disk queue, networking, burst balance, replica lag, and aggregate DB Load when published for the instance
- **Tags** — all instance tags
- **Aurora cluster awareness** — writer/reader roles derived from cluster membership, with failover priority for readers
- **Cluster detail** — writer and reader endpoints, members and promotion tiers, network/security configuration, backup settings, and tags
- **Cluster metrics** — the standard CloudWatch monitoring charts overlay one labeled series per member instance, matching the cluster-level comparison workflow in the AWS console

### Route53

Browse hosted zones, view and manage DNS record sets, and test DNS resolution.

- **Hosted Zones** — zone name, public/private type, record count, comment. Filterable.
- **Record Sets** — name, type (color-coded), TTL, values (with alias target display), routing policy. Filterable.
- **Record Detail** — full values, alias info, routing policy details (weighted, latency, failover, geolocation), health check ID
- **Test DNS** — resolve a record via the Route53 `TestDNSAnswer` API with `t` — shows response code, nameserver, and resolved data
- **Create/Edit/Delete Records** — create (`n`) or edit (`e`) records via `$EDITOR` with JSON templates, delete (`x`) with confirmation

### OpenTofu / Terraform (TF)

Manage infrastructure-as-code workspaces directly from e9s. Point at any directory containing `.tf` files to browse state, run plans, and apply changes.

- **Path Completion** — interactive directory picker with tab-completion and fuzzy directory matching as you type
- **State Browser** — list all resources in state with type, name, and module path. Filterable. Drill in to view full `state show` output.
- **Plan Visualization** — runs `tofu plan -json` and parses the structured output into a clean, readable table:
  - Color-coded actions: `+ create` (green), `~ update` (yellow), `- delete` (red), `-/+ replace` (magenta)
  - Summary header with counts: `+3 ~1 -1`
  - Drill into individual changes to see before->after attribute diffs with add/change/remove color coding
  - Changes sorted: deletes first, then replaces, updates, creates
- **Apply** — explicitly confirms and applies the exact saved plan shown in the plan browser; direct TUI apply remains interactive
- **Init** — confirms backend/provider/module effects before running `tofu init` with `i`
- **Force Unlock** — break-glass removal of a stale state lock with `U` (GUI: **Force unlock…**); the lock ID is prefilled from the last lock error and the action is confirmed before running `tofu force-unlock`
- **Save Workspaces** — bookmark directories for quick access with `W`
- **Workspace Variables** — the GUI opens, creates, and saves `terraform.tfvars`
  in the theme-aware built-in editor, rejects stale on-disk overwrites, and
  invalidates any plan made from the previous variables
- Auto-detects `tofu` vs `terraform` in PATH

## Installation

### Prerequisites

- **Go 1.24+** — [install](https://go.dev/doc/install)
- **AWS credentials** configured via any standard method (`~/.aws/credentials`, environment variables, IAM role, SSO)
- **session-manager-plugin** (required only for ECS Exec)

### Build from source

```bash
git clone https://github.com/dostrow/e9s.git
cd e9s
go build -o e9s .
```

Or install directly to your `$GOPATH/bin`:

```bash
go install github.com/dostrow/e9s@latest
```

### Experimental GTK 4 GUI

The `poc/gtk4-gui` branch includes an experimental native-Wayland GTK frontend
for ECS, CloudWatch Logs, CloudWatch Alarms, SSM Parameter Store, Secrets Manager,
Lambda, CodeBuild, EC2, ECR, RDS, S3, DynamoDB, SQS, Route53, and
OpenTofu/Terraform. It shares
connection, query, mutation, and log services with the TUI while remaining a
separate, build-tagged executable.

```bash
# Requires GTK 4, GtkSourceView 5, VTE development files, a C compiler, and pkg-config
make build-gui
GDK_BACKEND=wayland ./e9s-gui
```

The full GUI build uses GtkSourceView 5 for highlighted source editors and GTK 4
VTE for embedded ECS Exec, Session Manager, OpenTofu operation terminals, and a
persistent local Terminal Dock. Toggle the dock with the Header Bar button,
Ctrl+backtick, or `F12`; hiding it preserves the running shell. When opened from an
active OpenTofu workspace, a new dock shell starts in that workspace directory.
Tabs support nested Split Right and Split Down terminal panes. Use `Ctrl+Alt+R`
or `Ctrl+Alt+D` to split the focused pane and `Ctrl+Alt+Arrow` to move focus
through the tab's panes. Exited shells are removed automatically, and exiting
the final shell hides the empty drawer.
On Ubuntu or Debian, install
`libgtksourceview-5-dev` and `libvte-2.91-gtk4-dev` in addition to the GTK
prerequisites; AWS's `session-manager-plugin` is required at runtime.

In the GUI, `Ctrl+Shift+P` or `?` opens the same kind of command palette,
covering the current page's toolbar actions, saved items, plugin actions, and
every module and sub-view.

See the [GUI development guide](docs/gui-development.md) for distro packages and
the [PoC results](docs/gui-poc-results.md) for measurements and the go/no-go
decision. Deferred Git provenance, OpenTofu ownership indexing, and configurable
editor-mode designs are recorded in the [GUI expansion roadmap](docs/gui-roadmap.md#deferred-cross-cutting-architecture).

### Cross-compile

```bash
GOOS=linux GOARCH=amd64 go build -o e9s-linux-amd64 .
GOOS=linux GOARCH=arm64 go build -o e9s-linux-arm64 .
GOOS=darwin GOARCH=arm64 go build -o e9s-darwin-arm64 .
GOOS=windows GOARCH=amd64 go build -o e9s.exe .
```

## Dependencies

### Session Manager Plugin (for ECS Exec)

The `e` keybinding (shell into container) requires the AWS Session Manager Plugin binary in your `PATH`.

**Ubuntu/Debian:**

```bash
curl "https://s3.amazonaws.com/session-manager-downloads/plugin/latest/ubuntu_64bit/session-manager-plugin.deb" -o session-manager-plugin.deb
sudo dpkg -i session-manager-plugin.deb
```

**macOS (Homebrew):**

```bash
brew install --cask session-manager-plugin
```

**Amazon Linux / RPM:**

```bash
curl "https://s3.amazonaws.com/session-manager-downloads/plugin/latest/64bit/session-manager-plugin.rpm" -o session-manager-plugin.rpm
sudo yum install -y session-manager-plugin.rpm
```

**Windows:**

Download and run the installer from:

```
https://s3.amazonaws.com/session-manager-downloads/plugin/latest/windows/SessionManagerPluginSetup.exe
```

Verify: `session-manager-plugin --version`

> **Note:** ECS Exec also requires `enableExecuteCommand: true` on the ECS service and appropriate SSM permissions on the task IAM role. See the [AWS docs](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/ecs-exec.html) for setup details.

## Usage

```
e9s [flags]

Flags:
  -c, --cluster string   ECS cluster (skips to service list)
  -m, --mode string      Start in module: ECS, EC2i, ECR, RDS, CWL, CWA, SSM, SM, S3, Lambda, DDB, SQS, CB, R53, TF
  -r, --region string    AWS region (default: from AWS config)
  -p, --profile string   AWS profile name
      --refresh int      Auto-refresh interval in seconds (default: 5)
  -h, --help             Help
  -v, --version          Version
```

### Examples

```bash
# Interactive — start at mode picker
e9s

# Jump straight into DynamoDB
e9s -m DDB

# Jump directly to an ECS cluster's services
e9s -c my-cluster

# Use a specific AWS profile and region
e9s -p production -r us-east-2

# Start in SQS mode in a specific region
e9s -m SQS -r eu-west-1
```

## Key Bindings

### Global

| Key | Action |
| --- | --- |
| `:` or `?` | Command palette and context help — browse or fuzzy-search the current view's commands, modes, and global actions |
| `` ` `` | Open mode switcher |
| `ctrl+p` | Go-to palette: modules, saved bookmarks, plugin actions, and loaded resources; `enter` on the first row reopens the current mode's entry picker |
| `ctrl+e` | Edit config in `$EDITOR` |
| `ctrl+r` | Switch AWS region |
| `j`/`k` or `↑`/`↓` | Navigate up/down |
| `Enter` | Drill into selected item |
| `Esc` | Go back to parent view |
| `q` | Quit |
| `/` | Filter/search |
| `R` | Refresh data |
| `PgUp`/`PgDn` | Scroll by page |

### Command Palette

Press `:` or `?` to open the palette; it replaces the old help overlay. With
an empty query it lists the current view's commands, global commands, and "Go to" entries for every enabled
module, grouped by section with each command's shortcut on the right, plus a
legend of movement keys. Type to fuzzy-filter: matches favor word starts
(`fnd` finds **F**orce **n**ew **d**eployment), search also covers the
selected resource, the view name, and synonyms (`ssh` finds ECS Exec and SSM
sessions), and typing a command's exact shortcut ranks it first.

- Saved bookmarks from every enabled module (log paths, SSM prefixes, secret
  filters, bucket and function searches, queues, tables, PartiQL queries,
  OpenTofu workspaces, and Cost Explorer views) and every configured plugin
  action are listed too, so `:` then a bookmark name jumps straight there.
- "Switch AWS region" opens a second, searchable step listing regions
  (`:` `region` `enter` `euw2` `enter`).
- Rows already loaded in a module's top-level list this session (clusters,
  services, queues, functions, buckets, tables, log groups, alarms, projects,
  instances, repositories, zones, RDS clusters and instances, secrets, and
  parameters) are searchable too. Type `@` to search only those. Choosing
  one switches to its list with the row selected; `enter` then opens it, so a
  jump never fetches data or reveals a value by itself. Resources appear only
  in search results, never in the unfiltered list.
- `ctrl+p` opens the palette in go-to mode (modules, saved bookmarks, plugin
  actions, and resources), led by "Reopen <mode> entry picker" so
  `ctrl+p` `enter` still opens the mode's prefix/search prompt.
- `↑`/`↓` (or `ctrl+n`/`ctrl+p`, `tab`/`shift+tab`) move, `enter` runs, `esc` closes.
- Commands run through the same key handler as their shortcut, so every
  confirmation still applies. Destructive commands are marked `⚠`.
- After you run a command that has a shortcut, the status bar shows a tip
  with its key.
- Your three most recent commands are repeated in a Recent section right after
  the current view's commands (they also keep their usual place) and rank
  higher in searches; history is kept per frontend in
  `$XDG_STATE_HOME/e9s/palette-tui.json` (default `~/.local/state/e9s`).
- A precise search for a command that lives in another view shows it dimmed
  with where it is available, rather than nothing.
- Rebind the palette with `keybindings: { command_palette: "<key>" }` in the
  config file.

### ECS — Service List

| Key | Action |
| --- | --- |
| `r` | Force new deployment (with confirmation) |
| `s` | Scale — prompt for desired count |
| `d` | Service detail (deployments + events) |
| `L` | Tail logs for entire service |
| `m` | CPU/memory metrics + alarms |
| `S` | Standalone tasks (non-service) |

### ECS — Task List

| Key | Action |
| --- | --- |
| `l` | Tail logs for selected task |
| `x` | Stop task (with confirmation) |
| `e` | ECS Exec (shell into container) |

### ECS — Task/Lambda Detail

| Key | Action |
| --- | --- |
| `E` | View environment variables (with SSM/SM resolution) |

### Log Viewer

| Key | Action |
| --- | --- |
| `f` | Toggle follow mode (auto-scroll) |
| `t` | Cycle timestamps: relative → local → UTC |
| `/` | Search — jump to matches with `n`/`N` |
| `[`/`]` | Load older/newer log chunks |
| `y` | Copy log buffer to clipboard |
| `o` | Open log buffer in `$EDITOR` |
| `w` | Save buffer to file |
| `g`/`G` | Jump to top/bottom |

### CloudWatch Logs — Log Groups

| Key | Action |
| --- | --- |
| `space` | Multi-select groups for search |
| `l` | Tail selected group |
| `s` | Search selected groups |
| `W` | Save log path / group selection |

### CloudWatch Logs — Log Streams

| Key | Action |
| --- | --- |
| `l` | Tail selected stream |
| `L` | Tail entire log group |
| `s` | Search stream |
| `W` | Save log path |

### CloudWatch Alarms

| Key | Action |
| --- | --- |
| `t` | Toggle local/UTC timestamps |
| `/` | Filter alarms |

### CloudWatch Alarms — Detail

| Key | Action |
| --- | --- |
| `a` | Enable/disable alarm actions |
| `S` | Set alarm state (for testing) |

### SSM / Secrets Manager

| Key | Action |
| --- | --- |
| `Enter` | View value (SM shows pretty-printed JSON with tags) |
| `e` | Edit value (with confirmation) |
| `W` | Save prefix/filter |

### S3

| Key | Action |
| --- | --- |
| `Enter` | Browse into folder / view object detail |
| `D` | Download object or folder |
| `W` | Save bucket search |

### Lambda

| Key | Action |
| --- | --- |
| `Enter` | View function detail |
| `l` | Tail function logs |
| `s` | Search function logs |
| `E` | View environment variables (from detail) |
| `c` | Edit and upload ZIP function code (from detail) |
| `W` | Save search |

### DynamoDB — Items

| Key | Action |
| --- | --- |
| `Enter` | View item detail |
| `f` | Filter scan (attribute + operator + value) |
| `p` | PartiQL query |
| `]` | Load next page |
| `W` | Save PartiQL query |

### DynamoDB — Item Detail

| Key | Action |
| --- | --- |
| `e` | Edit field value via `$EDITOR` |
| `c` | Clone item via `$EDITOR` |

### SQS — Queue Detail

| Key | Action |
| --- | --- |
| `m` | View messages |
| `n` | Navigate to dead letter queue |

### SQS — Messages

| Key | Action |
| --- | --- |
| `p` | Poll for messages |
| `s` | Send message via `$EDITOR` |
| `c` | Clone & send message |
| `x` | Delete message |

### CodeBuild

| Key | Action |
| --- | --- |
| `b` | Start new build (with confirmation) |
| `t` | Toggle local/UTC timestamps (builds list) |

### CodeBuild — Build Detail

| Key | Action |
| --- | --- |
| `l` | View build logs |
| `s` | Search build logs (full, server-side) |
| `b` | Start new build |
| `x` | Stop build (if in progress) |

### EC2 — Instances

| Key | Action |
| --- | --- |
| `Enter` | View instance detail |
| `/` | Filter instances |

### EC2 — Instance Detail

| Key | Action |
| --- | --- |
| `e` | SSM session (shell into instance) |
| `c` | View console output |
| `S` | Start instance |
| `X` | Stop instance |
| `r` | Reboot instance |
| `T` | Terminate instance |

### RDS — Instances

| Key | Action |
| --- | --- |
| `Enter` | View instance detail |
| `/` | Filter instances |
| `Tab` | Switch between all instances and clusters |
| `g`/`G` | Jump to top/bottom of detail |

From the Clusters view, `Enter` drills into the selected cluster's member instances.

### ECR — Images

| Key | Action |
| --- | --- |
| `Enter` | View scan findings |
| `s` | Start on-demand scan |
| `y` | Copy image URI to clipboard |
| `x` | Delete image |

### Route53 — Records

| Key | Action |
| --- | --- |
| `Enter` | View record detail |
| `n` | Create new record |

### Route53 — Record Detail

| Key | Action |
| --- | --- |
| `t` | Test DNS resolution |
| `e` | Edit record |
| `x` | Delete record |

### OpenTofu — Resources

| Key | Action |
| --- | --- |
| `Enter` | View resource state detail |
| `p` | Run plan (parsed view) |
| `a` | Confirm and run apply (interactive outside the plan view) |
| `i` | Confirm and run init |
| `W` | Save workspace |

### OpenTofu — Plan

| Key | Action |
| --- | --- |
| `Enter` | View change detail (before/after diff) |
| `a` | Confirm and apply the exact reviewed plan |

### All Pickers (saved items)

| Key | Action |
| --- | --- |
| `d` | Delete selected saved entry |

### Cost Explorer

| Key | Action |
| --- | --- |
| `v` | Choose Overview, Breakdown, Anomalies, Resources, or a saved view |
| `R` | Confirm and force a paid cache refresh |
| `/` | Filter the current result rows |

### ElastiCache

The ElastiCache module browses replication groups, cache clusters, and
serverless caches. Select a resource to inspect topology, endpoints,
encryption and network configuration, tags, and recent CloudWatch metrics.
In the TUI, use `1`, `2`, and `3` to switch resource types.

### API Gateway

The API Gateway module covers REST, HTTP, and WebSocket APIs plus custom
domains. Details include stages and invoke URLs, routes/resources,
integrations, access-log destinations, domain mappings, tags, and recent
request, latency, and error metrics. In the TUI, use `1` through `4` to switch
between the four resource scopes.

### SQL Workbench

SQL Workbench provides connection-scoped PostgreSQL query tabs in both the GTK
and terminal frontends. Query text and tab names are restored after restart;
results and credentials remain process-local. The GUI can run the selected
text, the statement at the cursor, or the full tab. The TUI supports the latter
two operations from its inline multiline editor. Every statement of a run keeps
its result: choose one from the GUI's result list or with `<` and `>` in the
TUI, and export the selected result set to CSV. When a statement fails, the run
stops there and shows the error, the line it starts on, and the results of the
statements before it.

In the GTK frontend, double-clicking a saved connection opens a query tab and
leaves the connection list in place. To browse a connection's database objects,
right-click the connection (or press the Menu key or Shift+F10) and choose
*Browse database objects*; the same item is on a query tab's right-click menu,
and the toolbar's *Browse objects* button shows the active tab's objects. The
browser belongs to a query tab, because inserting names and previewing rows act
on that tab: browsing from a connection uses the active tab when it is on that
connection, otherwise the connection's most recently used tab, and opens a tab
only when the connection has none. Back returns to the connection list.

The object browser is a lazy PostgreSQL object explorer in the Browser Pane.
Expand schemas and then tables, views, materialized views,
sequences, or functions; tables and views expand one level further into their
columns. Selecting an object exposes Structure and Definition beside query
Results. Object and column names can be inserted with toolbar actions or
dragged directly into the editor; relation drags are schema-qualified while
column drags insert the quoted column name. Other object actions can preview
100 rows, generate a quoted `SELECT`, copy the qualified name, or refresh
metadata. Expansion, selection, filter, and scroll position are retained
independently for each connection tab.

The TUI exposes the same lazy hierarchy inside each query tab with `o`. Use
Enter to expand schemas, categories, tables, and views, `i` to insert the
selected quoted name, and `I` to insert its fully qualified name. This keeps
catalog discovery available without pretending that terminal drag-and-drop is
a useful interaction metaphor.

Connections support PostgreSQL password files, ephemeral password prompts,
RDS IAM tokens, Secrets Manager, the RDS Data API, and optional SSM port
forwarding. A per-connection `pgpass_file` is tried before the ordered global
`sql.pgpass_files` list and the platform default. Files must be private (`0600`
on Unix). Passwords and generated IAM tokens are never written to e9s config or
tab state. Direct connections using `verify-full` can set a per-connection
`sslrootcert` path to a PEM CA bundle when the signing certificate is not in the
platform or PostgreSQL default trust store.

Queries are read-only by default. Data-changing SQL requires both the global
`sql.allow_writes` setting and a separately confirmed, per-tab break-glass
control. The tab control always returns to locked when e9s starts. Unless both
allow writes, the tab's session is also read-only on the server, so a function
called from a `SELECT` cannot change data either; `set_config` is refused for
the same reason. Locking a tab with an open transaction makes that transaction
read-only. `ROLLBACK` is allowed in a locked tab, but committing needs writes
enabled. Values are shown as PostgreSQL renders them in text, as psql does.

#### Dry runs and reports

Verification and remediation scripts can be checked before anything is kept:

- **Dry run** (`D` in the TUI) runs the whole tab inside a transaction that e9s
  always rolls back. Temporary tables, row locks and changes all end with it.
- **Run in transaction** (`A`) runs the whole tab inside a transaction and then
  asks whether to commit, listing the rows each statement changed. Keep it open
  to review the results first, then commit or roll back.
- A script written for psql often brackets itself with `BEGIN` and a final
  `ROLLBACK` or `COMMIT`. Both modes use the script's `BEGIN`, including any
  isolation level, and drop its final `COMMIT` or `ROLLBACK`, because e9s
  decides how the transaction ends. A `COMMIT`, `ROLLBACK` or `BEGIN` anywhere
  else would end e9s's transaction early, so the run is refused and the line is
  named; savepoints are fine.
- The **Report** shows the whole run as text in the style of psql: each
  statement with its line, its result table or command tag, the failure, and
  anything e9s did on the session's behalf. Open it with the GUI's Report tab
  or `v` in the TUI, and save it to a file (`X` in the TUI) to keep a record of
  a verification run.
- On Data API connections both modes use a Data API transaction, which the
  Data API ends after three minutes idle.

Scripts written for psql run unchanged when they use only the psql commands
that matter for a script's output. `\echo` and `\qecho` name the result that
follows them, in the result list and the report. `\set ON_ERROR_STOP on`,
`\pset`, `\timing` and `\x` are ignored, and the run says so: e9s always stops
at the first error. Any other psql command, such as `\i`, `\copy`, `\gset` or a
`\set` variable, is refused with its line before anything runs, because running
the SQL without it would not do what the script intends. Server notices and
warnings, such as `RAISE NOTICE` output from a `DO` block, are shown with the
statement that raised them and appear in the report.

#### Sessions and transactions

Each query tab has its own PostgreSQL connection, so a transaction belongs to
the tab that opened it: other tabs on the same connection profile cannot see or
disturb it. The object browser uses a separate read-only connection per profile
and never runs inside a tab's transaction.

- **Open transactions are shown.** After `BEGIN`, the tab shows how long the
  transaction has been open, with Commit (which asks first) and Roll back. In
  the TUI these are `C` and `B`.
- **Failed transactions are rolled back.** When a statement fails inside a
  transaction, e9s rolls the transaction back at once, so its locks are
  released, and says so.
- **Nothing discards a transaction silently.** Closing the tab, reconnecting
  it, or quitting e9s asks first when a transaction is open; going ahead rolls
  it back. A lost connection is reported, and SQL is run again on a fresh
  connection only when the tab was locked and no transaction was open. If the
  connection is lost during `COMMIT`, e9s says the outcome is unknown.
- **Half-finished runs are not kept.** When a run that opened a transaction
  stops early, because a statement failed or the run was cancelled, e9s rolls
  that transaction back rather than offer half a script for commit.
- **Long runs can be followed and stopped.** The status line shows which
  statement is running and on which line. Cancel (the GUI's Cancel button, or
  `esc` in the TUI while a run is in progress) asks PostgreSQL to stop the
  statement; the connection stays open and any transaction is rolled back.
  `statement_timeout_seconds` sets a per-connection limit for any statement.
- **Forgotten transactions end on the server.** Each tab's session sets
  `idle_in_transaction_session_timeout` (300 seconds by default, or
  `idle_in_transaction_timeout_seconds` per connection), so PostgreSQL ends a
  session left idle in a transaction and rolls it back.
- **Data API connections** run each statement on its own, so e9s refuses
  `BEGIN`, `COMMIT` and other transaction control there rather than let them do
  nothing; use Dry run or Run in transaction instead.

## Configuration

Config is stored at `~/.config/e9s/config.yaml` (XDG convention). Press `ctrl+e` to edit it in your `$EDITOR`, or it hot-reloads on file changes.

```yaml
defaults:
  cluster: my-cluster
  region: us-east-2
  profile: ""
  refresh_interval: 5
  # Pause automatic polling after inactivity; 0 disables the idle pause.
  idle_timeout: 300
  # Pause automatic polling at this conservative known session cost; 0 disables.
  cost_guard_usd: 1
  default_mode: ""        # start in this mode (e.g. "ECS", "CWL", "SQS")
  save_dir: ~/Downloads   # default directory for file saves

display:
  timestamp_format: relative  # "relative" or "absolute"
  max_events: 50              # events fetched by a normal log-viewer request
  max_log_lines: 1000         # entries retained by each newly opened log viewer

gui:
  # Local and embedded operation terminals; configurable up to 1,000,000 lines.
  terminal_scrollback_lines: 10000

# Explicitly trusted external-action plugins. Relative manifest paths resolve
# from this config file; name is an optional local friendly-name override.
plugins:
  - name: DICOMweb Operations
    manifest: /path/to/dicomweb-infra/.e9s/plugin.yaml

# Enable/disable modules (all enabled by default)
modules:
  ecs: true
  cloudwatch_logs: true
  cloudwatch_alarms: true
  ssm: true
  sm: true
  s3: true
  lambda: true
  dynamodb: true
  sqs: true
  codebuild: true
  ec2_instances: true
  ecr: true
  rds: true
  route53: true
  tofu: true
  cost_explorer: true
  elasticache: true
  api_gateway: true
  sql_workbench: true

# Saved bookmarks (managed via W/d keys in the TUI)
ssm_prefixes: []
sm_filters: []
s3_searches: []
lambda_searches: []
log_paths: []
dynamo_tables: []
dynamo_queries: []
sqs_queues: []
cost_views:
  - name: Service spend — 30 days
    days: 30
    metric: UnblendedCost
    group_by: SERVICE

# SQL Workbench connection metadata. Passwords and IAM tokens are never saved.
sql:
  allow_writes: false
  pgpass_files:
    - ~/.pgpass
  connections:
    - name: Production reporting
      resource_kind: rds-cluster
      resource_id: reporting-prod
      host: reporting.cluster-example.us-east-2.rds.amazonaws.com
      port: 5432
      database: reporting
      user: analyst
      auth: pgpass # pgpass, iam, secrets-manager, password, or data-api
      pgpass_file: ~/.pgpass-reporting # optional per-profile first choice
      sslmode: verify-full
      sslrootcert: ~/.postgresql/rds-ca-bundle.pem # optional PEM CA bundle
      idle_in_transaction_timeout_seconds: 300 # optional; ends sessions left in a transaction
      statement_timeout_seconds: 0 # optional; cancels statements that run longer

exclude_services: []
```

CLI flags override config file values.

Plugin actions appear under a separate **Plugins** heading in the GUI module
rail and in the TUI mode picker. e9s renders their launch forms, shows the exact
command and directories for review, then gives the process a real terminal for
its own interactive prompts. Register and validate plugins under the GUI's
**Settings → Plugins** tab or the TUI's **Settings (`SET`) → Plugins** page. See
[External-action plugins](docs/plugins.md).

## AWS Permissions

Your IAM identity needs permissions for whichever modules you use:

| Module | API Calls |
| --- | --- |
| ECS browse | `ecs:ListClusters`, `ecs:DescribeClusters`, `ecs:ListServices`, `ecs:DescribeServices`, `ecs:ListTasks`, `ecs:DescribeTasks`, `ecs:DescribeContainerInstances` (EC2-backed task links) |
| ECS operations | `ecs:UpdateService`, `ecs:StopTask` |
| ECS Exec | `ecs:ExecuteCommand`, `ssmmessages:*` |
| Task definitions | `ecs:DescribeTaskDefinition` |
| CloudWatch Logs | `logs:DescribeLogGroups`, `logs:DescribeLogStreams`, `logs:FilterLogEvents`, `logs:GetLogEvents` |
| CloudWatch Alarms | `cloudwatch:DescribeAlarms`, `cloudwatch:DescribeAlarmHistory`, `cloudwatch:EnableAlarmActions`, `cloudwatch:DisableAlarmActions`, `cloudwatch:SetAlarmState` |
| CloudWatch Metrics | `cloudwatch:GetMetricData` |
| SSM parameters | `ssm:GetParametersByPath`, `ssm:GetParameter`, `ssm:GetParameters`, `ssm:PutParameter` |
| Secrets Manager | `secretsmanager:ListSecrets`, `secretsmanager:GetSecretValue`, `secretsmanager:PutSecretValue`, `secretsmanager:CreateSecret` |
| S3 | `s3:ListBuckets`, `s3:ListObjectsV2`, `s3:HeadObject`, `s3:GetObject`, `s3:GetObjectTagging` |
| Lambda | `lambda:ListFunctions`, `lambda:GetFunction`, `lambda:UpdateFunctionCode` (code editing only) |
| DynamoDB | `dynamodb:ListTables`, `dynamodb:DescribeTable`, `dynamodb:Scan`, `dynamodb:GetItem`, `dynamodb:UpdateItem`, `dynamodb:PutItem`, `dynamodb:ExecuteStatement` |
| SQS | `sqs:ListQueues`, `sqs:GetQueueAttributes`, `sqs:ReceiveMessage`, `sqs:ChangeMessageVisibility`, `sqs:DeleteMessage`, `sqs:SendMessage`, `cloudwatch:GetMetricData` |
| CodeBuild | `codebuild:ListProjects`, `codebuild:BatchGetProjects`, `codebuild:ListBuildsForProject`, `codebuild:BatchGetBuilds`, `codebuild:StartBuild`, `codebuild:StopBuild` |
| RDS browse | `rds:DescribeDBInstances`, `rds:DescribeDBClusters`, `cloudwatch:GetMetricData` |
| Cost Explorer | `ce:GetCostAndUsage`, `ce:GetCostForecast`, `ce:GetAnomalies`; resource view also uses `ce:GetCostAndUsageWithResources` |
| ElastiCache | `elasticache:DescribeReplicationGroups`, `elasticache:DescribeCacheClusters`, `elasticache:DescribeServerlessCaches`, `elasticache:ListTagsForResource`, `cloudwatch:GetMetricData` |
| API Gateway | `apigateway:GET` for REST/HTTP/WebSocket APIs, stages, routes/resources, integrations, domains, and mappings; `cloudwatch:GetMetricData` |
| SQL Workbench | Direct PostgreSQL uses no AWS API unless IAM (`rds-db:connect`), Secrets Manager (`secretsmanager:GetSecretValue`), or SSM tunneling (`ssm:StartSession`) is selected. Data API profiles use `rds-data:ExecuteStatement` plus secret access. |
| EC2 browse | `ec2:DescribeInstances`, `ec2:DescribeNetworkInterfaces`, `ec2:DescribeSecurityGroups`, `ec2:DescribeSecurityGroupRules`, `ec2:DescribeVpcs`, `ec2:DescribeSubnets`, `ec2:DescribeVolumes`, `ec2:GetConsoleOutput`, `elasticloadbalancing:DescribeLoadBalancers`, `elasticloadbalancing:DescribeListeners`, `elasticloadbalancing:DescribeTargetGroups`, `elasticloadbalancing:DescribeTargetHealth` |
| EC2 operations | `ec2:StartInstances`, `ec2:StopInstances`, `ec2:RebootInstances`, `ec2:TerminateInstances` |
| EC2 SSM session | `ssm:StartSession`, `ssmmessages:*` |
| ECR browse | `ecr:DescribeRepositories`, `ecr:DescribeImages`, `ecr:DescribeImageScanFindings` |
| ECR operations | `ecr:StartImageScan`, `ecr:BatchDeleteImage` |
| Route53 browse | `route53:ListHostedZones`, `route53:ListResourceRecordSets`, `route53:TestDNSAnswer` |
| Route53 operations | `route53:ChangeResourceRecordSets` |

## License

[MIT](LICENSE)
