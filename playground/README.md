# wallpick in the browser

The page builds the local Go module for WebAssembly. Go and its browser runtime come from the same installation. No external JavaScript packages or services are required.

From this directory, run the following with Go 1.23 or newer and a POSIX shell.

```sh
./build.sh
python3 -m http.server 8080 --bind 127.0.0.1 --directory site
```

Open [localhost:8080](http://127.0.0.1:8080/). The server only serves static files. Your inputs stay in the tab. Rebuild after changing Go, CSS or JavaScript. Publish the contents of `site/` to any static host. Keep the Go runtime and font licenses alongside the generated files.
