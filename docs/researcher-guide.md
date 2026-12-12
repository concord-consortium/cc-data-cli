# cc-data: Researcher Guide

This guide is for **Concord Consortium researchers** who want to pull their report
data onto their own machine and ask questions of it, either in plain English
through Claude Code, or directly with SQL.

`cc-data` replaces the "log into the report server → run a report → download a CSV
→ open it somewhere → join it against answers by hand" cycle with a local
workflow: pull the data once into a named **dataset**, then ask questions of all
of it at once: student answers, the full history of how those answers evolved,
clickstream action logs, and file attachments (audio, saved CODAP/SageModeler
documents), across many runs, activities, and classes in one place.

`cc-data` lets you query a dataset directly with SQL, the full power of a
database over all of your report data at once. But you do not need to know SQL to
use it: the most common way to work with `cc-data` is to talk to Claude Code in
ordinary language and let it pull and query the data for you, with SQL there
whenever you want to run it yourself.

> **You can create report runs here as well as download them.** `cc-data reports
> create` turns a filter into a run without the web form, and `cc-data reports
> filter-options` lists the values you may filter on, so Claude can assemble a
> filter and make the run for you. The report server's web interface still works
> the same way if you prefer it; either way, `cc-data` downloads the result.

---

## 1. Installing the CLI

`cc-data` ships **prebuilt binaries for macOS and Linux** (on any other platform,
including Windows, you can build from source, see below). The macOS builds are
signed and notarized by Apple, so they install and run without security prompts.

### macOS (recommended: Homebrew)

```
brew tap concord-consortium/tap
brew trust concord-consortium/tap
brew install cc-data
```

- The trust command is required. Homebrew 6.0 and later make you trust a third-party
  tap before installing from it (a supply-chain security measure).
- Homebrew installs into its own prefix and removes the download quarantine, so
  there is no Gatekeeper prompt.
- Don't have Homebrew? Install it first from [brew.sh](https://brew.sh).

**Without Homebrew:** open the latest release on the
[Releases page](https://github.com/concord-consortium/cc-data-cli/releases) and,
under **Assets**, download the archive whose name ends in `_darwin_arm64.tar.gz`
(Apple Silicon) or `_darwin_amd64.tar.gz` (Intel). Unpack it and move `cc-data`
onto your `PATH`. The binary is notarized, so on first run macOS does a quick
online check with Apple and then lets it run.

### Linux (x86-64)

With Homebrew on Linux:

```
brew tap --trust concord-consortium/tap
brew install cc-data
```

Or download directly. Find the current version on the
[Releases page](https://github.com/concord-consortium/cc-data-cli/releases) (the
tag looks like `v0.1.0`); the assets follow the pattern
`cc-data_<version>_<os>_<arch>.tar.gz`. Set `VERSION` to that version without the
leading `v`:

```
VERSION=X.Y.Z   # replace with the current version from the Releases page, e.g. 0.1.0
curl -fsSL -o cc-data.tar.gz \
  "https://github.com/concord-consortium/cc-data-cli/releases/download/v${VERSION}/cc-data_${VERSION}_linux_amd64.tar.gz"
tar xzf cc-data.tar.gz
sudo mv cc-data /usr/local/bin/
```

Only x86-64 (amd64) Linux has a prebuilt binary; on ARM Linux, build from source.

### Build from source (any platform)

```
git clone https://github.com/concord-consortium/cc-data-cli.git
cd cc-data-cli
go build -o cc-data .
```

Requires Go 1.25 or newer and a C compiler (Xcode Command Line Tools on macOS,
`gcc`/`clang` on Linux), because the embedded DuckDB database is a cgo dependency.
A source build reports its version as `dev`, which is expected.

---

## 2. First-time setup

Two one-time steps: log in, then connect `cc-data` to Claude Code.

### Step 1: Log in

```
cc-data login
```

This opens your browser, you log in to the report server the normal way, and a
token is stored securely in your operating system's keychain (macOS Keychain,
Linux Secret Service, or Windows Credential Manager; where no OS keychain is
available, such as some headless Linux setups, it falls back to a protected file
in your config folder). You stay logged in until the token expires or you
`cc-data logout`.

- With no options, login targets the **production portal, `learn.concord.org`**.
- To use a different portal, name an environment: `cc-data login staging`. The
  environments researchers use are `prod` and `staging` (`prod` also accepts
  `production`, and `staging` also accepts `stage`); there is a third, `dev`,
  that points at a portal and report server running on your own machine, for
  people developing `cc-data` itself. Naming an environment this way sets both
  the portal and the report server that goes with it, so a staging login does
  not end up pointed at the production server unless you explicitly say
  `--server`. Each portal is a separate login with its own data.
- `--portal` still takes a full hostname when you need one that has no short
  name, e.g. `cc-data login --portal learn.portal.staging.concord.org`, and the
  environment names work there too (`--portal staging`). Every spelling of a
  known portal brings the same paired report server with it.
- Which report server a login uses is decided in this order: an explicit
  `--server`, then the server paired with the portal you landed on, then the
  server of the environment you named, then the `server_url` in your config,
  then the built-in production default. A known portal always brings its own
  paired server, and naming an environment covers a portal that has none (so
  `cc-data login dev --portal localhost:3005` still talks to the dev report
  server), which leaves `server_url` for a portal you reach without either; when
  something outranks it, the login prints a line saying which server it used.
- Logins are per portal: you can be logged into several at once, and each
  dataset belongs to exactly one of them.

Most researchers only ever use production (`learn.concord.org`); the staging
portals (like `learn.portal.staging.concord.org`) are for testing. You don't
"switch" between portals; every dataset and command names its portal, so being
logged into more than one simply lets you work with each.

> **You always run `cc-data login` yourself: this is a deliberate security
> boundary.** Claude never drives the browser login on your behalf. Authenticating
> to the report server is what grants access to real student data, so that step is
> kept in your hands and out of the automated loop: a human completes the browser
> login, and the resulting token lives in your OS keychain where Claude can use it
> but never sees it. If Claude hits an expired or missing token it will stop and
> ask you to run `cc-data login` rather than trying to authenticate itself.

### Step 2: Connect it to Claude Code

```
cc-data init
```

This does three things:

1. Installs the **cc-data skill** into Claude Code, teaching Claude how to fetch
   and query your data.
2. Registers the **cc-data MCP server** with Claude Code so Claude can call
   `cc-data` directly.
3. Adds a one-line pointer to Claude's configuration file (`CLAUDE.md`, in your
   home folder) so Claude knows the skill exists.

Run it once. It's safe to re-run: it reports "already registered" rather than
duplicating anything. (Pass `--no-mcp` if you only want the skill and not the MCP
server.) After this, start (or restart) Claude Code and you're ready.

---

## 3. Using cc-data in Claude Code

Once setup is done, **just ask Claude in plain English.** Claude recognizes when
your question is about report data and uses `cc-data` to answer it, creating a
dataset, downloading the runs it needs, and querying across them.

You might say things like:

> "Pull report run 584 from learn.concord.org into a dataset called `wildfire`,
> and download the answers and history for it too."

> "In the `wildfire` dataset, how many students answered each question, and what
> did they write for the open-response prompt on page 3?"

> "Download the student-actions log for run 187 and tell me how much time each
> student spent on task and who disengaged."

> "Pull the CLUE documents and their history for Student ID Mapping run 612 into
> `dataflow`, and show me what each student changed in their Dataflow program,
> in order."

Claude will download what it needs, run the queries, and explain the results.
Under the hood it's the same commands you could run yourself (see §4), so you can
always ask Claude to "show me the SQL you ran" or "give me that as a CSV."

A few things worth knowing about the division of labor:

- **You** log in (`cc-data login`) and decide when data is no longer needed.
- **Claude** downloads runs, organizes them into datasets, and writes/runs the
  queries.
- Claude reads a lightweight **summary** of a dataset (labels, counts, coverage)
  to orient itself; it does not dump raw student records into the conversation
  unless you ask it to query them, which is an explicit step.

This guide covers **Claude Code**, which is what `cc-data init` sets up. A
one-click **Claude Desktop** extension that uses the same underlying
`cc-data mcp` server is planned but not yet available; `cc-data init` does not
configure Claude Desktop today. When the skill is not installed, Claude reads the
same guidance through the MCP server's `guide` tool, so a session with only the
MCP server knows the same views and caveats.

---

## 4. Using cc-data yourself (in the terminal)

You don't have to go through Claude: you can drive `cc-data` directly. A full
session looks like this.

### Find your report runs

`cc-data` downloads runs from the report server, whether you generated them in
the web form or made them here. To see which runs you can pull, and their IDs:

```
cc-data reports list
```

This lists your report runs with their `run_id`, `slug`, execution and state
(add `--json` to include the `report_type`). (Add `--portal <portal>` for a
non-production portal; `--portal staging` works as well as the full hostname.)
Through Claude, the same thing is just asking "what report runs do I have?"

Execution is how the run produces its result. An `async` run is computed by
Athena in the background, so its state is that query's: `succeeded`, `running`,
or `(none)` before the query starts. A `sync` run is a Portal report, computed
fresh from the portal database every time you ask for it, so its state is always
`live`.

A state of `failed` means the query itself failed. The list doesn't say why; run
`cc-data get report <run_id>` on that run to see the reason and what to do about
it.

### Make a run without the web form

`cc-data reports filter-options --dimension cohort` lists the values you may
filter on, and `cc-data reports create` turns a filter into a run:

```
cc-data reports create --report-slug student-answers --report-filter '{"cohort":[1]}'
```

Use `--report-filter-file <path>` when the filter is too long to quote. To take a
fresh snapshot of a run you already have, `cc-data reports duplicate <run-id>`.
Portal reports are computed live, so re-reading one with `get report --refresh`
gives you current data and duplicating one needs `--force`.

To pull a whole cohort's work without authoring an Athena report at all, create a
`student-id-mapping` run and fetch answers, history, attachments and the three
`get clue-*` commands by its run id; the Report types section describes that path.

### A complete session

```
# 1. Create a dataset to hold your data (named <portal>/<name>)
cc-data dataset create learn.concord.org/wildfire

# 2. Download a run's data into it (use a run_id from `reports list`)
cc-data get report   584 --dataset learn.concord.org/wildfire
cc-data get answers  584 --dataset learn.concord.org/wildfire
cc-data get history  584 --dataset learn.concord.org/wildfire
# attachments reference answer/history records, so fetch those first
cc-data get attachments 584 --dataset learn.concord.org/wildfire
# for a CLUE cohort: documents first, so the history pull can count owners
cc-data get clue-documents 584 --dataset learn.concord.org/wildfire
cc-data get clue-history   584 --dataset learn.concord.org/wildfire
cc-data get clue-content   584 --dataset learn.concord.org/wildfire

# 3. Ask a question with SQL
cc-data query --dataset learn.concord.org/wildfire \
  "SELECT question_id, count(*) AS answered FROM answers GROUP BY question_id"

# 4. Or explore interactively
cc-data repl --dataset learn.concord.org/wildfire
```

If you've configured a default portal, you can use a bare dataset name
(`wildfire`) instead of the full `learn.concord.org/wildfire`. The queryable views
(`reports`, `answers`, `history`, ...) are described in the next section.

### Recent logs

A Student Actions run reads a nightly copy of the logs, so it can be up to a day
behind. To see what a class did minutes ago, pull its recent logs by its portal
class id:

```
cc-data get recent-logs 590 --dataset learn.concord.org/wildfire
```

This reads the class's log events from 00:00 UTC yesterday onward, about two
minutes behind live, into the `recent_logs` view. Run it again later and it asks
only for what is new: each pull stores a cursor, and the next one sends it back.
Pulls overlap by ten minutes, and an event pulled twice is kept once.

- **`--refresh`** ignores the cursor and reads the whole window again. Use it when
  you suspect events arrived late, since one delivered more than ten minutes after
  it happened can fall between two cursor pulls.
- **`--start` and `--end`** read part of the window, each as epoch milliseconds or
  a time such as `2026-10-21T14:00:00Z`. They leave the stored cursor as it was.
- **Days before the window** come from a Student Actions run. Its events go to
  `logs`, not `recent_logs`, so for the hours both cover an event is in each view;
  `log_events` has it once, so count from it.
- If a dataset goes more than a day or two without a pull, its cursor expires. The
  next pull reads the whole window again and warns that events since the last pull
  but before the window are only in a Student Actions run.

CLUE logs only for students launched from the portal, so a CLUE class has rows
only for them.

### Getting results out

By default `query` prints a table. For analysis in R, Python, or a spreadsheet,
pick a machine-readable format and redirect it to a file:

```
cc-data query --dataset learn.concord.org/wildfire --format csv \
  "SELECT * FROM answers" > answers.csv
```

`--format` accepts `table` (the default), `csv`, `json`, or `jsonl`. Working
through Claude instead? Just ask it to "save those results as a CSV", it runs the
same command.

---

## 5. How datasets are organized

A **dataset** is a named, single-portal workspace that you fill with as many
downloads as you like, different runs, activities, classes, or time periods, so
you can query across all of them together. Datasets are stored on your own machine
in a `cc-data` folder in your home folder, organized by portal (for example, a
dataset named `wildfire` on `learn.concord.org` lives in
`cc-data/learn.concord.org/datasets/wildfire/`).

- A dataset is identified by `<portal>/<name>`, e.g.
  `learn.concord.org/wildfire`. (If you set a default portal, a bare `wildfire`
  works too.) The portal here is always a full hostname, never an environment
  name: it is also the folder your data lives in. `staging/wildfire` is refused
  with the hostname to use, rather than quietly making a dataset under a portal
  called `staging` that you could never log in to. For the same reason the
  `default_portal` setting takes a full hostname, and `cc-data` refuses to start
  if you put an environment name there.
- Into a dataset you can pull seven kinds of data for a run. Runs of two
  aggregate metrics reports can give only the report CSV (see Report types).
  - **report**: the report CSV (answers reports, and log/action reports).
  - **answers**: the raw student answer records.
  - **history**: the full series of how each answer's interactive state evolved.
  - **attachments**: the files answers reference: open-response audio, and
    offloaded (too-big-to-inline) CODAP/SageModeler documents.
  - **clue-documents**: the run's CLUE documents, with owner, unit and problem.
  - **clue-history**: every entry of each CLUE document's edit history (CLUE
    document history, not the interactive-state history above).
  - **clue-content**: each CLUE document's current content.
- **A dataset never holds duplicate data.** If you re-download a run, or pull two
  overlapping runs, records are matched by identity (this learner's answer to this
  question; one snapshot in that answer's history; one CLUE document, one entry of
  its edit history, or a document's current content) and updated in place: the
  freshly downloaded copy wins. So you can pull freely without creating duplicates.
  Report CSVs are the exception: each run's CSV is kept whole, so two overlapping
  report runs each hold their copy of a row in `reports`, and two overlapping log
  runs each hold their copy of an event in `logs`; `log_events` has it once.
- Because of that, to **compare data over time** (e.g. answers in the fall vs. the
  spring), make a **separate dataset per pull** and query across them.
- Datasets are **purely local** and can contain **sensitive student data**:
  names in CSVs, class/teacher labels, and incidental PII in free-text answers.
  Delete or purge them when you're done (`cc-data dataset purge <ref>`); don't
  archive them to shared drives.

When you (or Claude) query a dataset, the data is exposed as a set of SQL
**views** you can ask questions of:

<!-- A test parses this table (internal/guidance/guard_test.go) to check it lists every view
     the code registers. Keep one view per row with its name first, in backticks. The parser
     reads this whole section, not just the table, so any bullet here that opens with a
     backticked name is read as a view too. -->

| View | What it holds |
|---|---|
| `reports` | Report CSV rows across all runs, with a `run_id` column. Covers both answer reports and log/action reports. |
| `answers` | Student answers, one current record per learner-question. |
| `history` | Every interactive-state snapshot, how each answer evolved over time. |
| `clue_documents` | One row per CLUE document: its owner, class, unit, problem and offering, with the raw Firestore and RTDB metadata. `tools` is its tool list, `n_tools` how many, and `created_at` when it was created, as a UTC timestamp; a stored value that is not the right kind is kept in `tools_unparsed` or `created_at_unparsed`. |
| `clue_history` | Every entry of each CLUE document's edit history, with its action normalized (`action`, `tile_id`, `shared_model_id`), the stored entry as JSON in `entry_json`, and its document's owner (`doc_uid`), class, unit, investigation, problem and offering. CLUE document history, not the interactive-state `history` above. |
| `clue_content` | Each CLUE document's current content as JSON in `content_json`, with tile summaries (`n_tiles`, `tile_types`, `tile_type_counts`, `n_dataflow_tiles`, `n_rows`, `n_shared_models`, `n_annotations`) and its document's class, unit, investigation, problem and offering, joined to the others by `doc_id`. |
| `clue_patches` | One row per edit inside each CLUE history entry (a JSON patch: `op`, `path`, `value`), with its entry's ids, clocks and action, the tile it touched, and its position in the entry (`rec_idx`, `patch_idx`). Order by `doc_id, idx, entry_id, rec_idx, patch_idx`, which is unique. |
| `report_prompts` | The prompt and correct-answer text for each question. |
| `logs` | Log/action report rows with `parameters` and `extras` parsed as JSON, and both of the row's clocks as UTC timestamps: `event_time` from the client device's clock, `received_time` from the server's. |
| `recent_logs` | A class's log events from the last day or two, from `cc-data get recent-logs`, with a Student Actions run's columns, the same four parsed columns as `logs`, and `_class_id` in place of `run_id`. Kept apart from `logs`: an event a Student Actions run also holds is in both, and `log_events` has it once. |
| `log_events` | Each log event once, however many log runs and recent-log pulls hold it, matched on the event's `id`. Count events here rather than in `logs` or `recent_logs`. It has a Student Actions run's columns and the four parsed columns, plus `run_ids` (the log runs holding the event) and `_class_id` (the class whose recent-logs pull holds it). |
| `attachment_files` | One row per downloaded file (audio, saved docs) with its type and local path. |
| `attachment_states` | The saved CODAP/SageModeler state the current answer points at. |
| `attachment_content` | The text/JSON content of every saved CODAP/SageModeler snapshot, queryable and diffable. |
| `student_id_mapping` | One row per learner from Student ID Mapping runs, with the ids that join them to their answers and history. |
| `student_metadata` | One row per learner from Student Metadata runs: name, username, class, school, teachers, permission forms. |
| `run_answers` | Every answer with the `run_id` of each run that holds it: `SELECT count(*) FROM run_answers WHERE run_id = 584` counts one run's answers. Join it to `student_id_mapping` on `remote_endpoint = run_remote_endpoint` to count learners by `user_id`. |
| `run_membership`, `downloads` | Provenance: which run's fetch covered which records, and what each download was, including whether its run hid names. |

A few things to know before analyzing CLUE documents with these views:

- **Each entry has two clocks.** `created` is the student's device clock and
  `server_created` is the server's. Use `created` for how long things took inside
  one document, and `server_created` to compare documents, since device clocks
  can be off by about a minute either way.
- **Put entries in order by `idx` and then `entry_id`.** Some documents repeat or
  skip `idx` values for entries that are really different, and an entry with no
  `idx` comes after the rest of its document.
- **Always sort patches yourself.** `clue_patches` comes in no particular order.
  Sort by `doc_id, idx, entry_id, rec_idx, patch_idx`, and use that whole list in
  any window function (such as `lag`), or results can change from one run to the
  next.
- **The action is not the edit.** Most documents record their edits under one
  catch-all action ending in `setProgram`, so questions about individual edits
  belong on `clue_patches`.
- **Some patches are the program running, not the student.** Paths containing
  `program/values/`, `demoOutput` or `tickEntries/`, and actions ending in
  `content/step` or `tickAndProcess`, which make up most history entries, are
  written while a program runs. Actions and paths are full paths, so match them
  with `LIKE` (`action LIKE '%content/step'`). No view filters them out, so leave
  them out yourself when the question is about what the student did.
- **A `replace` patch shows only the new value**, so whether a student came back
  to a setting shows up only in the sequence of patches.
- **A missing value is not a null value.** A patch with no value at all (every
  `remove`, and some `add` and `replace` patches written without one) has
  `value IS NULL`; a patch that sets something to null has a `value` whose
  `json_type` is `'NULL'`. Both print as `null`, so test for the difference in
  your query, and find removals with `op = 'remove'`.
- **Unparseable JSON keeps its original text.** In `clue_history`, an entry the
  query engine cannot parse has NULL `entry_json`, keeps its text in
  `entry_json_unparsed`, and produces no `clue_patches` rows. The stored
  `parse_ok` is the server's verdict; `entry_json IS NOT NULL` shows the query
  engine's verdict. They can disagree: the query engine rejects a split emoji the
  server accepted, but accepts a trailing comma, `NaN`, or `Infinity` that the
  server rejected. In `clue_content`, `content_json_unparsed` keeps content the
  query engine cannot parse, and `parse_ok` reports the query engine's verdict.
- **There is no per-run `clue_patches`.** To look at one run's patches, keep the
  entries that run's `clue_history_<run>` view holds: `WHERE (doc_id, entry_id) IN (SELECT
  doc_id, entry_id FROM clue_history_584)`.
- **A big CLUE dataset is worth materializing** (below), since `clue_patches`
  unpacks every entry each time it is read. A window over all the patches has to
  sort them, so on a big dataset select only the columns the window needs, and
  leave out `value` unless it uses it.

### Speeding up a large dataset

Every query re-reads the JSONL and CSV files your downloads produced. That is
fine for a few thousand answers and slow once a dataset runs to gigabytes.
`cc-data dataset materialize <ref>` writes each view to a compressed Parquet file
that queries read instead, while the copy is still current:

```
<data-root>/<portal>/datasets/<name>/materialized/<view>.parquet
```

A few things worth knowing about that folder.

- **It never changes an answer.** A query returns the same rows either way. When a
  later download changes a file a view reads, that view quietly goes back to
  reading the raw files, and `cc-data dataset show <ref>` tells you which views
  are worth refreshing.
- **The path is stable, and the files are ordinary Parquet.** Any tool that reads
  Parquet, DuckDB, pandas or Polars, can open one directly without going through
  cc-data, which is the point of the fixed path: analysis scripts can hardcode it.
- **You can delete the folder whenever you like**; queries go back to the raw
  files, `cc-data dataset show <ref>` names the views that did, and materializing
  again rebuilds them. cc-data itself removes a finished `.parquet` only when you
  purge or delete the whole dataset, so a script of yours can rely on one being
  there until you say otherwise. The one exception is housekeeping: if a run is
  interrupted partway through, the next run clears the half-written file it left
  behind.
- **It is bigger than the one view you care about**, for two reasons. `reports`
  unions the same log CSVs `logs` reads, and `log_events` has their events again,
  so each carries those rows (on a 200,000-row log fixture, a 5.4 MB
  `reports.parquet` beside a 9.5 MB `logs.parquet`). And a view's derived columns
  cost nothing until they are written down: `logs` carries both `parameters` and
  its parsed `parameters_json`, which together with the other derived columns is
  about 45% of that file.
- **`dataset show` and `dataset list` report the folder's size separately**, so
  you can see at a glance what deleting it would reclaim.

If a view reads a file that is no longer on disk, materializing refuses that view
rather than writing a short Parquet, names the file, and tells you both ways to
fix it; other views are still written, and the command exits non-zero so a script
stops. `--allow-partial` builds from what is there anyway and says how much of
the declared input it used.

### Report types

You generate report runs in the report server, and `cc-data` downloads whichever
runs you've created. Every report the API exposes is fetchable with `get report`
and queryable through the same `reports` view. `cc-data` records each run's type
(shown by `dataset show`) so you can tell them apart.

Reports come in two flavors. **Athena reports** (`execution` `async`) are
computed in the background from the log archive, so a run has a query state and
its result never changes once it succeeds. **Portal reports** (`execution`
`sync`) are computed from the Portal database every time you ask for them, so
`reports list` shows their state as `live` and re-pulling one with
`get report --refresh` is how you get current data. Such a run carries no
`report_type` of its own; `cc-data` labels the download it records `portal`.

**Athena student data, one row per student:**

- **Student Answers** (slug `student-answers`, type `answers`): the most detailed
  student report: student, class, teacher, and school identity plus each student's
  answer to every question in the resource(s) in your query. This is "what each
  student answered."
- **Assignment Usage by Student** (slug `student-assignment-usage`, type `usage`),
  the same student/class/teacher/school identity and per-resource summary counts
  (such as the total number of questions and answers), but **without** the
  individual answer text. Good for participation and completion at a glance.

**Athena action logs, one row per logged event (a clickstream):**

- **Student Actions** (slug `student-actions`, type `log`): the low-level log
  event stream for learners: focus, scroll, page changes, model- and tool-level
  interactions, and idle/timeout events, each with timing. This is the data behind
  the process, engagement, and sequence questions in the next section.
- **Student Actions with Metadata** (slug `student-actions-with-metadata`, type
  `log`), everything in Student Actions plus Portal roster columns (student,
  teacher, class, school, permission forms, portal ids), so you can break behavior
  down by student, class, or teacher.
- **Teacher Actions** (slug `teacher-actions`, type `log`): the same kind of event
  stream but for **teacher** actions (in activities, the Teacher Edition, and the
  class dashboard), filtered by teacher and/or activity over a date range.

The three `log` reports share the same clickstream columns; `student-answers` and
`student-assignment-usage` share the same per-student, per-resource shape.

**Portal reports, computed live.** Two of them name a set of learners, and a run
of either is a valid run id for `get answers`, `get history`, `get attachments`
and the three `get clue-*` commands, so they are what you use to pull those
learners' work without authoring an Athena report first:

- **Student ID Mapping** (slug `student-id-mapping`): the portal ids and the
  `run_remote_endpoint` that joins each learner to their stored records, and no
  names. It becomes the `student_id_mapping` view.
- **Student Metadata** (slug `student-metadata`): the human-readable context
  (name, username, class, school, teachers, permission forms), joining to
  Student ID Mapping on `learner_id`. Names are hidden unless you are an admin
  who cleared the hide-names option. It becomes the `student_metadata` view.

One row per learner is a property of the two **views**, not of the CSVs behind
them. The portal groups these reports by the learner's enrollment row rather
than by the learner, so a downloaded CSV can in principle list a learner twice;
the views resolve that to a single row, and pick the same one every time.

**A warning about names.** When a run hides names, `student_name` holds the
student's id number and `username` holds a hash, under those same column names.
Most reports that carry names work this way, so if you pull runs under different
roles, or before and after an admin clears the option, one dataset can hold both
kinds of value in one column. `cc-data` records which each run was: read
`hide_names` on the `student_metadata` view, or for any other report join
`downloads` and say which download you mean (`... JOIN downloads d ON d.run_id =
r.run_id AND d.type = 'report'`), before you count or group by a name. That
`d.type` matters: a run you pulled answers and history for has a `downloads` row
each, so joining on `run_id` alone silently multiplies your rows. One more
quirk: because a hidden name is a number, that column can come back as a number
for one run and text for another, so compare it as text
(`student_name::VARCHAR`) when you work across runs. It is empty for downloads
made before `cc-data` started recording this, which is not the same as "names
were shown".

The rest are aggregate metrics: *Summary Metrics by Assignment*, *Detailed
Metrics by Assignment*, *Teacher Status*, *Detailed Metrics by School*, and
*Summary Metrics by Subject Area*. They download like any other report, but the
two metrics-by-school and by-subject-area reports do not describe individual
learners, so a run of either cannot drive `get answers`, `get history`, `get
attachments` or the `get clue-*` commands and says so if you try.

---

## 6. What kinds of questions can I ask?

Here's the range of questions the data supports, grouped by the kind of data they
draw on. You can ask any of these of Claude in plain English: **you don't need to
know SQL.** The SQL snippets shown throughout this section are just there to
illustrate what Claude writes and runs for you under the hood; you can read them to
see what's happening, or copy them into `cc-data query --dataset <ref> "..."` if
you'd rather run them yourself, but you never have to write them.

### About what students answered (answers / report data)

- How many students answered each question? How many left it blank?
- What did students write for a given open-response prompt?
- For a numeric or multiple-choice question, what's the distribution of answers?
- Which students got a particular question right?

```sql
-- Response counts per question
SELECT question_id, count(*) AS answered
FROM answers
GROUP BY question_id
ORDER BY answered DESC;
```

### About how answers evolved (interactive state history)

- How did a student's CODAP document or model change over the session?
- What did the saved state look like at each snapshot, and what changed between
  them?
- Which students revised their answer versus answering once?

The `history` store and the `attachment_content` view make **every saved snapshot**
queryable, so you can diff a student's work across the whole session, not just
see the final state.

> **History is only captured where it was enabled in authoring.** Interactive state
> history is recorded only for activities and sequences that have it turned on in
> the authoring system; for anything without it enabled, there's simply no
> snapshot series to download, and `get history` will come back empty. If you're
> counting on history for an analysis, confirm it was enabled for those activities
> before (or when) they ran.

### About how students worked (action logs / clickstream)

These come from the `student-actions` log report and are some of the richest
questions `cc-data` can answer:

- **Time on task**: how long was each student actively engaged? (Sum the spans
  *within* work sessions, not first-to-last wall-clock, which can cross days.)
- **Engagement / disengagement**: who hit idle warnings or let the session time
  out, and who worked straight through?
- **Navigation**: how did students move through the activity's pages, and in what
  order?
- **Tool interaction**: how many times did students adjust a bar chart, drag a
  slider, or run a model, and what values did they set?
- **Attention**: which interactives got the most focus and scroll time?
- **Revision behavior**: did students re-record audio responses or redo their
  work?

```sql
-- Idle warnings and timeouts per student (a disengagement signal)
SELECT user_id,
  count(*) FILTER (WHERE event = 'show_idle_warning') AS idle_warnings,
  count(*) FILTER (WHERE event = 'session_timeout')   AS timeouts
FROM reports
WHERE run_id = 187
GROUP BY user_id;
```

> Log timestamps come in two columns with different units: `time` is epoch
> **seconds** (`to_timestamp(time)`) and `timestamp` is epoch **milliseconds**
> (`to_timestamp(timestamp/1000)`). They are also different clocks, not one instant
> at two resolutions: `time` is the client device's clock and `timestamp` is server
> receipt, so prefer `timestamp` for ordering within a session. Order an event trace
> by one of these, not by row order.

### Broken down by class, school, or teacher (action logs with metadata)

With a `student-actions-with-metadata` run, any of the engagement questions above
can be grouped by `student_name`, `class`, `school`, or teacher.

### Across time (longitudinal)

Because each point-in-time pull is its own dataset, you can compare them
explicitly:

```sql
-- Answers as they stood in two pulls
SELECT * FROM fall_2026.answers
UNION ALL BY NAME
SELECT * FROM spring_2027.answers;
```

To run that yourself, name both datasets on the command line and give each an
alias to query it by (`--dataset` is repeatable, `alias=ref` sets the schema):

```
cc-data query \
  --dataset fall_2026=learn.concord.org/fall_2026 \
  --dataset spring_2027=learn.concord.org/spring_2027 \
  "SELECT * FROM fall_2026.answers UNION ALL BY NAME SELECT * FROM spring_2027.answers"
```

Ask Claude to "compare the `fall_2026` and `spring_2027` datasets" and it will
write the cross-dataset query for you.

### About how students built CLUE documents

These come from a run's CLUE documents, pulled by a Student ID Mapping run's id:
the documents first, then their history and content (§4 has the commands), then
`dataset materialize` once the dataset is large. §5 describes the four views.

- **What changed, and in what order**: every edit a student made to a document,
  one row per change, from `clue_patches`.
- **How long things took inside a document**: the time between a student's edits.
- **What a document holds now**: its tiles and their kinds, from `clue_content`.
- **What the student had on screen while editing**: the CLUE events in the logs
  carry which tab was open and whether the curriculum was showing.

```sql
-- One student's edits, in order, without the program's own output
SELECT p.doc_id, p.created, p.op, p.path
FROM clue_patches p JOIN clue_documents d USING (doc_id)
WHERE d.owner_type = 'user' AND d.uid = '1234'
  AND p.path NOT LIKE '%program/values/%'
  AND p.path NOT LIKE '%demoOutput%'
  AND p.path NOT LIKE '%tickEntries/%'
  AND coalesce(p.action, '') NOT LIKE '%content/step'
  AND coalesce(p.action, '') NOT LIKE '%tickAndProcess'
ORDER BY p.doc_id, p.idx, p.entry_id, p.rec_idx, p.patch_idx;
```

> Each edit has two times. `created` is the student's device clock, right for
> how long something took inside one document; `server_created` is the server's,
> right for comparing documents, since device clocks can be off by about a minute.
> Ask Claude which one an answer used.

On a big dataset that hasn't been materialized, a query like this one unpacks
every document's edits before the join narrows them, so materialize first, or
ask Claude to filter by the document ids directly.

---

## 7. Developing and publishing a package

A Researcher Dashboard **package** is a small program the dashboard runs for a
class on a short-lived virtual machine (the "runner"), which pulls the class's
data with `cc-data` and writes a short report. `cc-data package` lets you write
one on your own machine, run it the way the runner will, and publish it to the
dashboard's catalog with the cc-data login you already have.

### The loop

```
cc-data package init my-package          # writes manifest.json and run.py
# edit run.py and manifest.json
cc-data package run my-package --dataset learn.concord.org/my-package-dev --scope ~/scopes/class-6.json
cc-data package build my-package         # writes my-package/.cc-data-build/<name>-<version>.zip
cc-data package publish my-package/.cc-data-build/my-package-0.1.0.zip --portal prod
```

The `run.py` that `init` writes is a complete package: it finds or creates a
Student ID Mapping run for the class, pulls its answers, counts answers and
learners through `cc-data query`, and writes `display.md`, `summary.txt` and
`counts.json`. Change the counting and the display, and keep the rest.

### The scope file

`package run` needs to know which class to run for. On the VM the dashboard
supplies that; on your machine a scope file does, holding exactly these four keys:

```json
{
  "kind": "class",
  "id": "<the class hash>",
  "classes": [{"class_hash": "<the class hash>", "class_id": 6}],
  "assignments": [{"offering_id": 9, "runnable_id": 1234, "name": "Moth 1.2", "url": "https://..."}]
}
```

Keep it **outside the package directory**, or under a name starting with a dot
such as `.scope.json`, so `build` never ships a class hash in the zip.

### What `run` reproduces, and what it cannot

`run` stages exactly the files `build` would ship into
`<dir>/.cc-data-run/pkg/` and starts the package in an empty folder of its own,
`<dir>/.cc-data-run/work/`, as the runner starts it in its own home folder. It
writes the runner's `scope.json`, sets the runner's environment variables
(`RD_DATASET`, `RD_SCOPE_FILE`, `RD_OUTPUT_DIR` and the rest), points `TMPDIR`
at a private folder, `<dir>/.cc-data-run/tmp/`, that it deletes when the package
exits, as the runner does with one inside the home folder, applies the same
time limit, and reads the result as the runner does, including the 450,560-byte
(440 KiB) cap on `display.md` and reading `summary.txt` and `counts.json` only to
64 KiB, so a larger `counts.json` gives no counts. A package that reads a file
`build` leaves out, such as something under `local-data/`, fails locally as it
would on the VM.

Because the package does not start beside its own code, it must find its own
files from its script's location, such as
`os.path.join(os.path.dirname(os.path.abspath(__file__)), "tasks.json")` in
Python. A bare `open("tasks.json")` fails both here and on the VM.

What it cannot reproduce:

- **No sandbox.** The package runs as you, with your network. The VM runs it as
  its own user behind an egress proxy.
- **A few of your variables pass through.** `HOME`, `PATH`, your locale, the
  proxy settings and a handful of others reach the package, so its own `cc-data`
  calls find your login. Nothing else from your environment does. A private folder
  holding only a link to the `cc-data` running `package run` goes first on the
  package's `PATH`, so the package calls that same version rather than an older
  one installed elsewhere, and nothing else moves ahead of your `PATH`.
- **Python.** A `.py` entrypoint runs with `python3.11` when it is on your
  `PATH`, as on the VM, and otherwise with `python3` after a note saying so.

### Checked against report-server

`build` and `run` send the zip to report-server, which checks it against the
catalog's rules without publishing it, and `run` asks report-server whether the
package's `urls` patterns apply to the scope's assignments. A refusal stops the
command with report-server's own message. A report-server too old to have these
checks answers with a warning, and the command carries on: the package is then
unchecked until you publish it.

`build` also warns, and still writes the zip, when that version is already
published (bump `version` in `manifest.json`) or when the portal cannot store
packages yet.

### Publishing

`publish` sends the zip to the catalog with your cc-data token. A first publish
creates the package private to you; `--origin projects/<id>` publishes it as a
project's, and `--official` needs the publisher role. A portal whose report-server
has no package storage configured answers `UNPROCESSABLE` "publishing is not
configured for <server>" even though the zip itself passed every check.

### Files the commands leave in your package

`.cc-data-run/` (the last run's staged copy, working folder, inputs, outputs and
the package's data directory) and `.cc-data-build/` (built zips) each carry a
`.gitignore` of `*`, so git never commits them. **`.cc-data-run/` holds student data**
(`display.md` is drawn from it), so it is readable only by you, as datasets are.
`build` never ships either folder, nor any other path starting with a dot.

## 8. A few things to keep in mind

- **One dataset belongs to one portal.** Run IDs are specific to a portal (and to
  the report server behind it); the same run number on a different portal is a
  different run. Keep production and staging data in separate datasets.
- **Combining report types is fine: expect some blank columns.** You can keep
  different report types in one dataset (say, an answers report alongside an action
  log). Rows are combined by column name, so a column that only one report type
  has, for example the roster columns (`student_name`, `class`, `school`, ...) that
  a *student-actions-with-metadata* log adds over a plain *student-actions* log,
  shows up blank for rows from reports that don't carry it. Nothing is lost or
  misaligned; the blanks are expected. If you're asking about a column only some
  runs have, scope the question to a specific run.
- **Comparing over time means separate datasets.** Because re-pulling a run
  overwrites its records, to compare data across time (fall vs. spring, before vs. after), pull each
  point in time into its own dataset and query across them.
- **Counting students.** A distinct-student count is based on the Portal user, not
  on session or data-source identifiers, so a raw count of sessions or endpoints
  will overcount people. If a student count looks off, that's worth checking, or
  just ask Claude to "count distinct students."

---

## 9. Troubleshooting

- **`NOT_AUTHENTICATED`, or a prompt to "run `cc-data login`".** Your token is
  missing or expired. Run `cc-data login` (add `--portal` if you're not on
  production). Claude will stop and ask you to do this rather than logging in
  itself.
- **"Not found," or a run you can see in the report server comes back empty.**
  You're almost certainly pointed at a different portal or report server than the
  one that has the run. Run IDs are specific to a portal *and* to the report server
  behind it. Check what your login targets with `cc-data auth status`, and re-run
  `cc-data login` for the right environment if it's wrong: `cc-data login staging`
  sets the portal and its report server together, which is the usual fix for this.
- **"dataset is busy" / "download busy".** Another `get` or query is already
  running against that dataset. Wait for it to finish and retry; `cc-data`
  serializes access so a dataset is never left half-written.
- **Not sure what a command expects.** Every command has real help, e.g.
  `cc-data get answers --help`, the authoritative reference for its flags.

---

## 10. Sensitive data and cleanup

Downloading turns a transient export into a durable local corpus that can contain
student names and other PII. Keep only what you need, and purge datasets when you
no longer need them:

```
cc-data dataset list          # see what you have, and how old each dataset is
cc-data dataset purge <ref>   # remove a dataset's data from disk
```

Presigned attachment links are short-lived, credential-free capabilities to a
student's file; don't paste them into shared or persistent channels.

To remove `cc-data`'s Claude Code integration (the skill, the `CLAUDE.md`
pointer, and the MCP registration), run `cc-data uninstall`. It leaves your
datasets untouched and prints
where they live, so you can decide what to keep and remove the rest with
`cc-data dataset purge`/`delete`.

---

For command-level detail, every command has real help: `cc-data get answers
--help`, `cc-data query --help`, and so on are the authoritative reference. For
the full design and security model, see the main [README](../README.md).
