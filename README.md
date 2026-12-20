# Bing Scrapper

A small Go command-line tool that searches Bing and prints the results in the terminal. The original project used Google, but Google blocked direct requests. This version uses Bing instead.

## Features

- Prints result title, URL, and description.
- Handles both desktop and mobile Bing result layouts.
- Supports pagination with `-pages`.
- Skips duplicate result URLs.
- Supports an optional HTTP or HTTPS proxy.
- Rotates the User-Agent header with each request.

## Requirements

- Go 1.26.8 or newer (see `go.mod`).

## Build

```bash
go build -o scrapper .
```

## Run

```bash
./scrapper
```

The search query is currently set in `main.go`:

```go
results, err := bingScrape("surajit jana", "en", proxyArg, *pages, 10, 10)
```

Change `"surajit jana"` to the query you want.

## Flags

| Flag     | Default             | Description                                                                                    |
| -------- | ------------------- | ---------------------------------------------------------------------------------------------- |
| `-pages` | `1`                 | Number of Bing result pages to fetch. Bing gives about 10 results per page. Must be 1 or more. |
| `-proxy` | `PROXY_URL` env var | Optional proxy URL, for example `http://host:port` or `https://host:port`.                     |

Examples:

```bash
# Fetch about 20 results
./scrapper -pages 2

# Use a proxy
./scrapper -proxy http://127.0.0.1:8080

# Or set the proxy with an environment variable
PROXY_URL=http://127.0.0.1:8080 ./scrapper
```

A proxy value without a scheme, such as `host:port`, is treated as `http://host:port`. Only `http` and `https` proxy schemes are supported.

## Output

```text
1. Result title
   https://example.com/page
   Short description of the result.
```

If no results are found, or a request fails, the tool prints an error and exits with code 1.

## Limits

- Bing may return fewer than 10 results on a page.
- In testing, Bing sometimes returned the same first page for `first=11`. The duplicate skip then removes those repeated links. If you get the same 10 results with `-pages 2`, Bing did not return new results.
- Google is not supported in this project. Google blocks direct requests from this network with an "enable JavaScript" page.
- The proxy must be an HTTP or HTTPS proxy. SOCKS5 is not supported yet.

## Project Files

- `main.go`: Command-line flags and output.
- `scrape.go`: Bing URL builder, request client, result parser, and scraping loop.
- `user_agent.go`: List of User-Agent strings.
- `domains.go`: Google domains list. Not used now.
- `google-scrapper`: Built binary.
