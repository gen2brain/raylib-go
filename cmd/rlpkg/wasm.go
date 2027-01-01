package main

import (
	_ "embed"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gen2brain/raylib-go/cmd/rlpkg/internal/icon"
)

//go:embed wasm/index.html
var indexHTML string

func packageJS(c *config) error {
	dir := filepath.Join(c.out, c.exe)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	build, root := goBuildJS, []string{"go", "env", "GOROOT"}
	if c.tinygo {
		build, root = tinygoBuildJS, []string{"tinygo", "env", "TINYGOROOT"}
	}
	if err := build(c, filepath.Join(dir, "app.wasm")); err != nil {
		return err
	}

	module := "raylib"
	if c.hasTag("es3") {
		module = "raylib-es3"
	}
	for _, ext := range []string{"js", "wasm"} {
		src := filepath.Join(c.rlDir, "libs", "wasm", module+"."+ext+".gz")
		data, err := readGzip(src)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "raylib."+ext), data, 0o644); err != nil {
			return err
		}
	}
	loader, err := os.ReadFile(filepath.Join(c.rlDir, "libs", "wasm", "raylib-go.js"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "raylib-go.js"), loader, 0o644); err != nil {
		return err
	}

	page := strings.Replace(indexHTML, "<title>raylib-go</title>", "<title>"+html.EscapeString(c.name)+"</title>", 1)
	if len(c.files) > 0 {
		var files []tarFile
		for _, f := range c.files {
			files = append(files, tarFile{path.Clean(f.name), int64(f.mode), f.data})
		}
		if err := writeTarGz(filepath.Join(dir, "resources.tar.gz"), files); err != nil {
			return err
		}
		page = strings.Replace(page, "assets: null", "assets: 'resources.tar.gz'", 1)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(page), 0o644); err != nil {
		return err
	}

	img, err := c.loadIcon()
	if err != nil {
		return err
	}
	favicon, err := icon.PNG(icon.Resize(img, 256))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "icon.png"), favicon, 0o644); err != nil {
		return err
	}

	data, err := wasmExec(root)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "wasm_exec.js"), data, 0o644); err != nil {
		return err
	}

	fmt.Fprintln(os.Stderr, dir)
	return nil
}

func goBuildJS(c *config, out string) error {
	return goBuildWith(c, []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"}, out, nil, nil, nil)
}

func tinygoBuildJS(c *config, out string) error {
	args := []string{"build", "-target", "wasm", "-o", out, "-tags", strings.Join(append(slices.Clone(c.tags), "nocgo"), ",")}
	if !c.debug {
		args = append(args, "-no-debug")
	}
	if c.ldflags != "" {
		args = append(args, "-ldflags", c.ldflags)
	}
	cmd := exec.Command("tinygo", append(args, c.pkg)...)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func wasmExec(env []string) ([]byte, error) {
	out, err := exec.Command(env[0], env[1:]...).Output()
	if err != nil {
		return nil, err
	}
	root := strings.TrimSpace(string(out))
	var data []byte
	for _, dir := range []string{"targets", "lib/wasm", "misc/wasm"} {
		if data, err = os.ReadFile(filepath.Join(root, dir, "wasm_exec.js")); err == nil {
			break
		}
	}
	return data, err
}
