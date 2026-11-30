# Computer Info

A simple application to display the local computer name and IP addresses

## Building

Built with [Wails](https://wails.io) (Go backend, plain HTML frontend, no Node.js needed).

Install the Wails CLI once:

```
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
```

Then build the Windows executable (output in `build/bin/`):

```
wails build
```

Or run with live reload while developing:

```
wails dev
```

Pushing a `v*` tag builds the executable in GitHub Actions and attaches it to a release.

## Usage

The latest windows executable is attached to the [releases](https://github.com/ryanehamil/computerinfo/releases)


## Contributing

Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

## License
[GNU GPL v3](https://choosealicense.com/licenses/gpl-3.0/)
