# Contributing

Use Go 1.26 or newer, Make, Bash and Node.js 24. Browser assets are plain HTML, CSS and JavaScript. The project has no npm runtime dependencies.

```sh
go mod verify
make check
make package
```

The default tests run without a Pi. Go tests use temporary account files and mock snapd responses. Node tests cover translation keys and browser language preferences. The optional hardware check reads local Linux sensor files on a Raspberry Pi with a Go toolchain.

```sh
SNAPD_PANEL_DEVICE_TEST=1 go test -run '^TestDeviceReadings$' -v ./internal/sensors
```

## Changes

- Format Go files with `gofmt`. Keep documentation, code comments and pull request descriptions in English.
- Use English UI messages as translation keys. Add Simplified Chinese strings in `web/zh-CN.js`. Check both languages at desktop and phone widths.
- Exercise changes to the privileged helper with mocked responses, including negative cases. Never test removal against a live system as part of the automated suite.
- Keep device config, certificates, keys and build output out of commits. Use fictional values in examples and screenshots.
- Explain how you tested the change. Mention any migration steps and whether an update restarts the service.
