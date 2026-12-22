package runtime

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	starlibbase64 "github.com/qri-io/starlib/encoding/base64"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.starlark.net/starlark"
)

func TestLoadEmptySrc(t *testing.T) {
	_, err := NewApplet(t.Context(), "test.star", []byte{}, WithTests(t))
	require.Error(t, err)
}

func TestLoadMalformed(t *testing.T) {
	src := "this is not valid starlark"
	_, err := NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.Error(t, err)
}

func TestLoadMainMustBeFunction(t *testing.T) {
	// This is legal
	src := `
load("render.star", "render")
def main():
    return render.Root(child=render.Box())
`
	app, err := NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	assert.NotNil(t, app)

	// As is this
	src = `
load("render.star", "render")
def main2():
    return render.Root(child=render.Box())

main = main2
`
	app, err = NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	assert.NotNil(t, app)

	// And this (a lambda is a function)
	src = `
load("render.star", "render")
def main2():
    return render.Root(child=render.Box())

main = lambda: main2()
`
	app, err = NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	assert.NotNil(t, app)

	// But not this, because a string is not a function
	src = `
load("render.star", "render")
def main2():
    return render.Root(child=render.Box())

main = "main2"
`
	_, err = NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.Error(t, err)

	// And not this either, because here main is gone
	src = `
load("render.star", "render")
def main2():
    return render.Root(child=render.Box())
`
	_, err = NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.Error(t, err)
}

func TestRunMainReturnsFrames(t *testing.T) {
	// This fails when run, because a box is not a frame
	src := `
load("render.star", "render")
def main():
    return [render.Box()]
`
	app, err := NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	assert.NotNil(t, app)
	screens, err := app.Run(t.Context())
	require.Error(t, err)
	assert.Nil(t, screens)

	// But a single frame is ok
	src = `
load("render.star", "render")
def main():
    return render.Root(child=render.Box())
`

	app, err = NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	assert.NotNil(t, app)
	screens, err = app.Run(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, screens)

	// And a list of frames is ok
	src = `
load("render.star", "render")
def main():
    return [render.Root(child=render.Box()), render.Root(child=render.Text("hi"))]
`
	app, err = NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	assert.NotNil(t, app)
	screens, err = app.Run(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, screens)
}

func TestRunMainAcceptsConfig(t *testing.T) {
	config := map[string]any{
		"one":     "1",
		"two":     "2",
		"toggle1": "true",
		"toggle2": "false",
	}

	// It's ok for main() to accept no args at all
	src := `
load("render.star", "render")
def main():
    return render.Root(child=render.Box())
`
	app, err := NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	assert.NotNil(t, app)
	roots, err := app.RunWithConfig(t.Context(), config)
	require.NoError(t, err)
	assert.Len(t, roots, 1)

	// And it can accept a (the) config dict
	src = `
load("render.star", "render")
load("assert.star", "assert")

def main(config):
	assert.eq(config.get("doesnt_exist", "foo"), "foo")

	assert.eq(config.str("doesnt_exist", "foo"), "foo")
	assert.eq(config.str("doesnt_exist"), None)

	assert.eq(config.bool("doesnt_exist", True), True)
	assert.eq(config.bool("doesnt_exist"), None)

	assert.eq(config.bool("toggle1"), True)
	assert.eq(config.bool("toggle2"), False)

	return [render.Root(child=render.Box()) for _ in range(int(config["one"]) + int(config["two"]))]
`
	app, err = NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	require.NotNil(t, app)
	roots, err = app.RunWithConfig(t.Context(), config)
	require.NoError(t, err)
	assert.Len(t, roots, 3)
}

func TestWhileStatement(t *testing.T) {
	src := `
load("render.star", "render")
def main():
    i = 0
    while i < 3:
        i += 1
    if i != 3:
        fail("while loop failed")
    return render.Root(child=render.Box())
`
	app, err := NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	assert.NotNil(t, app)
	roots, err := app.Run(t.Context())
	require.NoError(t, err)
	assert.Len(t, roots, 1)
}

func TestLoadMultipleFiles(t *testing.T) {
	mainSrc := `
load("render.star", "render")
def main():
    return render.Root(child=render.Box())
`
	schemaDefSrc := `
load("schema.star", "schema")
def get_schema():
    return schema.Schema(
        version = "1",
				fields = [],
		)
`
	vfs := fstest.MapFS{
		"main.star":       {Data: []byte(mainSrc)},
		"schema_def.star": {Data: []byte(schemaDefSrc)},
	}

	app, err := NewAppletFromFS(t.Context(), vfs, "multiple_files", WithTests(t))
	require.NoError(t, err)
	require.NotNil(t, app)

	assert.Equal(t, "1", app.Schema.Version)

	roots, err := app.Run(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, roots)
	assert.Len(t, roots, 1)

	// multiple main functions should fail
	vfs["main2.star"] = &fstest.MapFile{
		Data: []byte(mainSrc),
	}
	_, err = NewAppletFromFS(t.Context(), vfs, "multiple_files_multiple_mains", WithTests(t))
	require.Error(t, err)
}

func TestModuleLoading(t *testing.T) {
	// Our basic set of modules can be imported
	src := `
load("render.star", "render")
load("bsoup.star", "bsoup")
load("encoding/base64.star", "base64")
load("encoding/json.star", "json")
load("http.star", "http")
load("math.star", "math")
load("re.star", "re")
load("time.star", "time")

hello_b64 = "aGVsbG8gdGhlcmU="
hello_json = '{"hello": "there"}'
hello_re = 'he[l]{2}o\\sthere'

def main():
    if base64.decode(hello_b64) != "hello there":
        fail("base64 broken")
    if json.decode(hello_json)["hello"] != "there":
        fail("json broken")
    if http.get == None:
        fail("http broken")
    if math.ceil(3.14159265358979) != 4:
        fail("math broken")
    if re.findall(hello_re, "well hello there friend") != ("hello there",):
        fail("re broken")
    if time.parse_duration("10s").seconds != 10:
        fail("time broken")
    if bsoup.parseHtml("<h1>foo</h1>").find("h1").get_text() != "foo":
    	fail("bsoup broken")
    return render.Root(child=render.Box())
`
	app, err := NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	assert.NotNil(t, app)
	roots, err := app.Run(t.Context())
	require.NoError(t, err)
	assert.Len(t, roots, 1)

	// An additional module loader can be added
	loader := func(thread *starlark.Thread, module string) (starlark.StringDict, error) {
		if module == "hello.star" {
			return starlibbase64.LoadModule()
		}
		return nil, fmt.Errorf("invalid module: %s", module)
	}
	src = `
load("render.star", "render")
load("hello.star", "base64")
def main():
    if int(base64.decode("NDI=")) != 42:
        fail("something went wrong")
    return render.Root(child=render.Box())
`
	app, err = NewApplet(t.Context(), "test.star", []byte(src), WithModuleLoader(loader), WithTests(t))
	require.NoError(t, err)
	roots, err = app.Run(t.Context())
	require.NoError(t, err)
	assert.Len(t, roots, 1)
}

func TestDependency(t *testing.T) {
	// src.star depends on hello.star
	src := `
load("render.star", "render")
load("hello.star", "hello")

def main():
		if hello.world() != "hello world":
				fail("something went wrong")
		return render.Root(child=render.Box())
`

	helloSrc := `
def _world():
		return "hello world"

hello = struct(
	world = _world,
)
`

	vfs := fstest.MapFS{
		"src.star":   {Data: []byte(src)},
		"hello.star": {Data: []byte(helloSrc)},
	}

	app, err := NewAppletFromFS(t.Context(), vfs, "test", WithTests(t))
	require.NoError(t, err)
	if assert.NotNil(t, app) {
		roots, err := app.Run(t.Context())
		require.NoError(t, err)
		assert.Len(t, roots, 1)
	}

	// src2.star shouldn't be able to access private function from hello.star
	src2 := `
load("render.star", "render")
load("hello.star", "_world")

def main():
		return render.Root(child=render.Box())
	`

	vfs2 := fstest.MapFS{
		"src2.star":  {Data: []byte(src2)},
		"hello.star": {Data: []byte(helloSrc)},
	}

	_, err = NewAppletFromFS(t.Context(), vfs2, "test", WithTests(t))
	require.ErrorContains(t, err, "not exported")
}

func TestCircularDependency(t *testing.T) {
	// Module A depends on module B
	srcA := `
load("b.star", "b")
def a():
	return b.b()
`
	// Module B depends on module A
	srcB := `
load("a.star", "a")
def b():
	return a.a()
`
	vfs := fstest.MapFS{
		"a.star": {Data: []byte(srcA)},
		"b.star": {Data: []byte(srcB)},
	}
	_, err := NewAppletFromFS(t.Context(), vfs, "circular_dependency", WithTests(t))
	require.ErrorContains(t, err, "circular dependency")
}

func TestTimezoneDatabase(t *testing.T) {
	src := `
load("render.star", "render")
load("time.star", "time")
def main():
    # Fails if America/Los_Angeles is an unknown system.
	t = time.time(hour = 21, minute = 47, location = "America/Los_Angeles")
	return render.Root(child=render.Box())
`

	app, err := NewApplet(t.Context(), "test.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	assert.NotNil(t, app)
	_, err = app.Run(t.Context())
	require.NoError(t, err)
}

func TestZIPModule(t *testing.T) {
	// Create a new zip file to read from starlark
	// https://go.dev/src/archive/zip/example_test.go
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)
	files := []struct {
		Name, Body string
	}{
		{"readme.txt", "This archive contains some text files."},
		{"gopher.txt", "Gopher names:\nGeorge\nGeoffrey\nGonzo"},
		{"todo.txt", "Get animal handling licence.\nWrite more examples."},
	}
	for _, file := range files {
		f, err := w.Create(file.Name)
		require.NoError(t, err)
		_, err = f.Write([]byte(file.Body))
		require.NoError(t, err)
	}
	err := w.Close()
	require.NoError(t, err)

	src := `
load("compress/zipfile.star", "zipfile")
def main(config):
    z = zipfile.ZipFile(config.get("ZIP_BYTES"))
    print(z.namelist())
    zf = z.open("readme.txt")
    print(zf.read())
    return []
`

	// override the print function of the thread so we can check we got correct
	// values from the zip module.
	var printedText []string
	printFunc := func(thread *starlark.Thread, msg string) {
		printedText = append(printedText, msg)
	}

	app, err := NewApplet(t.Context(), "test.star", []byte(src), WithPrintFunc(printFunc), WithTests(t))
	require.NoError(t, err)
	require.NotNil(t, app)
	_, err = app.RunWithConfig(
		t.Context(),
		map[string]any{"ZIP_BYTES": buf.String()},
	)
	require.NoError(t, err)

	assert.Equal(t, []string{
		"[\"readme.txt\", \"gopher.txt\", \"todo.txt\"]",
		"This archive contains some text files.",
	}, printedText)
}

func TestReadFile(t *testing.T) {
	src := `
load("hello.txt", hello = "file")
load("assert.star", "assert")

def test_readall():
	assert.eq(hello.readall(), "hello world")

def test_readall_binary():
	assert.eq(hello.readall("rb"), b"hello world")

def main():
	pass

`

	helloTxt := `hello world`

	vfs := &fstest.MapFS{
		"main.star": {Data: []byte(src)},
		"hello.txt": {Data: []byte(helloTxt)},
	}

	app, err := NewAppletFromFS(t.Context(), vfs, "test_read_file", WithTests(t))
	require.NoError(t, err)
	app.RunTests(t)
}

func TestRoot(t *testing.T) {
	const name = "test_root.star"

	appDir := t.TempDir()
	otherDir := t.TempDir()

	f, err := os.CreateTemp(otherDir, name)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	err = os.Symlink(f.Name(), filepath.Join(appDir, name))
	require.NoError(t, err)

	app, err := NewAppletFromPath(t.Context(), appDir, WithTests(t))
	require.Error(t, err)
	require.Nil(t, app)
}

// TODO: test Screens, especially Screens.Render()

// Canceling the context stops top-level code, including in a loaded file.
func TestLoadStopsWhenContextIsDone(t *testing.T) {
	const spin = "while True:\n    pass\n"
	const mainFn = "def main():\n    return None\n"
	tests := map[string]fstest.MapFS{
		"main file": {
			"main.star": {Data: []byte(spin + mainFn)},
		},
		"loaded file": {
			"main.star":  {Data: []byte("load(\"a_lib.star\", \"x\")\n" + mainFn)},
			"a_lib.star": {Data: []byte(spin + "x = 1\n")},
		},
	}
	for name, vfs := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeoutCause(t.Context(), 50*time.Millisecond, errors.New("took too long"))
			defer cancel()

			done := make(chan error, 1)
			go func() {
				_, err := NewAppletFromFS(ctx, vfs, "main.star")
				done <- err
			}()
			select {
			case err := <-done:
				require.ErrorContains(t, err, "took too long")
			case <-time.After(10 * time.Second):
				require.FailNow(t, "load did not stop")
			}
		})
	}
}
