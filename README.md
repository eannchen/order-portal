# Order Portal

A small Go app for viewing and cancelling orders. It uses in-memory data and the standard library.

## Run locally

With Go 1.27 or later, install [Air](https://github.com/air-verse/air) once with `go install github.com/air-verse/air@latest`. From the repository root:

```sh
make run
```

Open the [order page](http://127.0.0.1:8080/). The server starts with one pending order, `ORD-1001`.

Air rebuilds and restarts the app when Go source or frontend assets change. Each restart resets the in-memory orders. Refresh the browser after the restart to load the new version.

The terminal prints one line per Orders API response with the method, path, HTTP status, and JSON body.

## Run tests

```sh
make test
```

[PORTAL-101](docs/jira/PORTAL-101-clarify-repeat-cancellation.md) tracks the cancellation issue.
