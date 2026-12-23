# ascii-art-web

## Description

`ascii-art-web` is a Go web application that turns plain text into ASCII art, served through a browser-based GUI. It builds on the original command-line `ascii-art` project by wrapping the same text-to-ASCII logic in an HTTP server with an HTML interface.

The site lets a user type text, pick one of three font styles (`standard`, `shadow`, `thinkertoy`), and get back a monospace ASCII rendering of their input, generated server-side and displayed directly on the page.

**Endpoints:**

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/` | Serves the home page (text input, banner selector, output area) |
| `POST` | `/ascii-art` | Accepts form data (`data`, `font`), returns the generated ASCII art rendered back into the page |

**HTTP status codes returned:**

- `200 OK` — request succeeded
- `400 Bad Request` — missing/invalid input, invalid banner name, malformed form body
- `400 Request Entity Too Large` — submitted text exceeds the 100 KB limit
- `404 Not Found` — a required template is missing
- `500 Internal Server Error` — unexpected failure (e.g. template execution error)

Only Go's standard library is used — no third-party packages.

## Usage

**Requirements:** Go installed (1.18+ recommended).

```bash
# from the project root
go run .
```

Then open your browser to:

```
http://localhost:8080
```

Type some text, choose a banner style, and click **generate**. The result appears on the same page.

**Running the tests:**

```bash
go test ./...
```

## Implementation details: algorithm

**1. Reading the banner font file**

Each banner (`standard.txt`, `shadow.txt`, `thinkertoy.txt`) stores every printable ASCII character (codes 32–126) as a 9-line block: 8 lines of character art, plus 1 blank separator line. The file is read with `os.ReadFile`, Windows-style `\r\n` line endings are normalized to `\n`, then split into a slice of lines with `strings.Split`.

**2. Mapping a character to its block**

For a character `c`, its block starts at:

```
startIndex := (int(c) - 32) * 9 + 1
```

Subtracting 32 aligns the character's ASCII code to index 0 (since the font file starts at the space character, code 32). Multiplying by 9 skips to the correct block. Adding 1 skips that block's leading blank separator line.

**3. Building the output**

- The input is split into lines on `\n` (including literal `\n` sequences from HTML textareas).
- For each input line, the algorithm loops 8 times (one per row of the banner characters) and, within each row, walks across every character in the line, appending that character's corresponding row from the font file.
- Characters outside the printable ASCII range (32–126) are currently skipped.
- Each of the 8 rows ends with a newline, producing the familiar multi-line "banner" look.

**4. Request validation, in order**

1. **Body size** — capped at 100 KB via `http.MaxBytesReader`; oversized requests get `413`.
2. **Form parsing** — `r.ParseForm()` must succeed, or the request is rejected as malformed (`400`).
3. **Required fields** — both `data` and `font` must be present and non-empty (`400` otherwise).
4. **Banner validity** — `font` must exactly match one of the three known banner filenames (`400` otherwise); this also blocks path traversal attempts (e.g. `../standard.txt`).
5. **Template execution** — if the HTML template itself fails to render, the request fails as a server error (`500`).

## Authors

- [abdeleaiso](https://github.com/abdeleaiso) & [asettar](https://github.com/asettar)