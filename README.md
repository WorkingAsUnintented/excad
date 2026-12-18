# excad

**Explore Caddy HTTP access logs in your terminal.** Start with an error rate,
open the paths behind it, then follow one client's requests in time order.
Every group leads back to the original JSON.

excad is a Go application built with Bubble Tea v2. It reads local files in
read-only mode and keeps the analysis in memory. It needs no database,
background service, or external API.

## Quick start

From the repository root, build with Go 1.26 or later and open the
[synthetic example](testdata/example.jsonl).

```sh
go build -buildvcs=false -o excad .
./excad testdata/example.jsonl
```

Press **Tab** for the action menu, use the
**arrow keys** to move, **Enter** to explore, **Esc** to go back, and **q** to quit.

### Interface language

English is the default. Use `--lang en` or `--lang fr` before the file or
directory to choose the starting language.

```sh
./excad --lang fr testdata/example.jsonl
./excad --lang en /var/log/caddy
```

Press **F2** or choose **Tab → Switch to French** (**Passer en anglais**
in French) to switch languages without restarting. The change applies to
the current session. It preserves your filters, sort order, selection, and
navigation history. Log data and custom classification labels stay unchanged.

### Find the failed searches

The example contains six requests across two domains. Three failed. Which
endpoint accounts for most of the failures?

1. Press **e** to show the three HTTP errors.
2. Press **u** to group by path without query parameters. Two different searches
   now appear together under `/search`.
3. Press **Enter** to see both requests. Press **j** to inspect the original JSON.
4. Press **Esc**, then **i** to follow the selected IP. Press **t** followed by
   **Enter** to remove the error filter. Repeat to remove the path filter.
   The timeline shows a successful retry one minute after the first failure.

## Open your own logs

```sh
./excad                         # Scan the current directory
./excad /var/log/caddy          # Scan one directory
./excad /var/log/caddy/site.log # Open a single file
./excad /path/to/access.log.gz  # Read a gzip archive directly
```

Directory scans include `.log`, `.gz`, `.jsonl`, and `.ndjson` files at the
top level. Each line should contain one Caddy JSON access record. Press
**v** to see how many lines were skipped and review file errors. Files are read once at startup.
Include each log only once to avoid counting overlapping records twice.

## Explore the data

- **Compare traffic** by domain, time, path, method, status, IP, user agent,
  or referrer. Inspect bytes transferred, mean latency, and p95 latency.
- **Narrow the results** with a local time range (**p**), text search (**/**),
  or a Go regular expression (**r**). Remove filters individually with **t**.
- **Regroup** the filtered requests with **g**. In the JSON view, select a
  scalar value and press **b** to group by its field, including nested fields.
- **Inspect traffic classifications** and the reason for each match. The
  [built-in rules](internal/traffic/rules.json) combine signals such as paths,
  methods, headers, and status codes. Labels are estimates. Distinct IP counts
  do not measure unique visitors.

To use your own ordered rules, run `./excad -rules rules.json /path/to/logs`.
See the [French user guide](DOC.md) for rule syntax, shortcuts, and examples.

## Development

```sh
make build
make test
```

The tests use synthetic data and temporary files. They run without access to
a Caddy server.

## License
Licensed under the SLP-1.0 license because apparently, even slop requires paperwork.
https://spl.sl0p.foo/
