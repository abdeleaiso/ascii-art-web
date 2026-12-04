# ascii-art-web

## Description
``ascii-art-web`` is a web-based interface for generating ASCII art. It provides a Go HTTP server and a graphical interface where users can enter text, choose a banner, and view the generated result.

Supported banners:

- ``standard``
- ``shadow``
- ``thinkertoy``

## Project Structure
```bash
ascii-art-web
|____README.md
|____server.go
|____shadow.txt
|____standard.txt
|____thinkertoy.txt
|____tranformToAscii.go
|____templates
| |____index.html
|____LICENSE
|____go.mod
```

## Requirement
The project require:
- Go 1.26 or newer
- HTML5 or newer 


## Usage
From the project root, start the server:

```bash
go run .
```
Open the address shown by the server in your web browser, enter text, choose a banner, and submit the form to generate ASCII art.

The application provides:

- ``GET /`` — displays the main page.
- ``POST /ascii-art`` — generates ASCII art from the submitted text and banner.

The server returns appropriate HTTP status codes, including ``200 OK``, ``400 Bad Request``, ``404 Not Found``, and ``500 Internal Server Error``.

## Implementation details: algorithm
1. The server handles `GET /` by parsing and rendering the HTML template from the `templates` directory.
2. When the user submits the form, `POST /ascii-art` reads the input text and selected banner.
3. The server validates the submitted values and checks that the banner is supported.
4. It loads the selected banner file and finds the line block for each character in the input.
5. It combines the character blocks line by line to produce the ASCII-art output.
6. The server renders the result in the response and returns the appropriate HTTP status code if an error occurs.


## Authors
- [Me](https://github.com/abdeleaiso)

## Licence
This project is licenced under the MIT. See the [LICENCE](https://github.com/abdeleaiso/ascii-art-web/blob/main/LICENSE) file for details