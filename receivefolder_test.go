package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-me/nsgo-localsend/internal/localsend"
)

// A folder the user picked is what the receiver writes into when it has no path.
var _ localsend.Folder = core.Directory{}

// documentTree stands in for an Android document tree: a folder with no path, read and written through its FS, whose files have content URIs.
type documentTree struct {
	dir  string
	root *os.Root
}

func newDocumentTree(t *testing.T) documentTree {
	t.Helper()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return documentTree{dir: dir, root: root}
}

func (d documentTree) Open(name string) (fs.File, error) { return d.root.FS().Open(name) }
func (d documentTree) Create(name string) (io.WriteCloser, error) {
	return d.root.Create(filepath.FromSlash(name))
}
func (d documentTree) Mkdir(name string) error { return d.root.Mkdir(filepath.FromSlash(name), 0o755) }
func (d documentTree) Rename(oldname, newname string) error {
	return d.root.Rename(filepath.FromSlash(oldname), filepath.FromSlash(newname))
}
func (d documentTree) Remove(name string) error { return d.root.Remove(filepath.FromSlash(name)) }
func (d documentTree) MediaURI(name string) (string, error) {
	return "content://tree/document/" + name, nil
}

// directory is the tree as the platform hands it to the app, granted writing when writable.
func (d documentTree) directory(writable bool) core.Directory {
	return core.Directory{Name: "Download", FS: d, Token: "content://tree/download", Writable: writable}
}

func TestPickedDirectoryWritesOnlyWithGrant(t *testing.T) {
	tree := newDocumentTree(t)
	content := []byte("into the picked folder")
	written, _, err := localsend.WriteInto(tree.directory(true), "a/b.txt", bytes.NewReader(content), int64(len(content)), nil)
	if err != nil || written != int64(len(content)) {
		t.Fatalf("written %d: %v", written, err)
	}
	if got, err := os.ReadFile(filepath.Join(tree.dir, "a", "b.txt")); err != nil || !bytes.Equal(got, content) {
		t.Fatalf("saved %q, %v", got, err)
	}
	_, _, err = localsend.WriteInto(tree.directory(false), "c.txt", bytes.NewReader(content), int64(len(content)), nil)
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("write without the grant: %v", err)
	}
}

// offerFile asks the app at port to take one file from p, answering the prepare-upload's response or its error once the app decides.
func offerFile(p *peer, port int, file localsend.File) <-chan prepared {
	answered := make(chan prepared, 1)
	body, _ := json.Marshal(localsend.PrepareUploadRequest{Info: p.self(), Files: map[string]localsend.File{file.ID: file}})
	go func() {
		res, err := http.Post(fmt.Sprintf("http://127.0.0.1:%d%s/prepare-upload", port, localsend.APIPrefix), "application/json", bytes.NewReader(body))
		if err != nil {
			answered <- prepared{err: err}
			return
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			data, _ := io.ReadAll(res.Body)
			answered <- prepared{status: res.StatusCode, err: fmt.Errorf("status %d: %s", res.StatusCode, data)}
			return
		}
		var out localsend.PrepareUploadResponse
		err = json.NewDecoder(res.Body).Decode(&out)
		answered <- prepared{status: res.StatusCode, response: out, err: err}
	}()
	return answered
}

type prepared struct {
	status   int
	response localsend.PrepareUploadResponse
	err      error
}

func waitPrepared(t *testing.T, answered <-chan prepared) prepared {
	t.Helper()
	select {
	case a := <-answered:
		return a
	case <-time.After(5 * time.Second):
		t.Fatal("prepare-upload did not answer")
	}
	return prepared{}
}

// androidApp starts the app as on Android with stored settings.
func androidApp(t *testing.T, s settings, options ...nsgotest.Option) *nsgotest.App {
	t.Helper()
	if nsgotest.Target() != "" {
		t.Skip("the target shows the system's folder picker")
	}
	data, _ := json.Marshal(s)
	options = append([]nsgotest.Option{nsgotest.Size(1000, 720),
		nsgotest.Environment(core.Environment{OS: core.OSAndroid, Locale: "en-US"}),
		nsgotest.Storage(map[string]string{"settings": string(data)})}, options...)
	return nsgotest.Start(t, Root, options...)
}

// storedSettings are the settings the app saved.
func storedSettings(t *testing.T, app *nsgotest.App) settings {
	t.Helper()
	var s settings
	raw, _ := app.Storage().GetItem("settings")
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		t.Fatalf("settings %s: %v", raw, err)
	}
	return s
}

func TestReceiveIntoPickedFolderOnAndroid(t *testing.T) {
	port := freePort(t)
	tree := newDocumentTree(t)
	app := androidApp(t, settings{Alias: "Test Phone", Port: port, Protocol: localsend.ProtocolHTTP, VerifyChecksums: true, Locale: "en"})
	waitServer(t, port)
	app.PickDirectories = func(r nsgotest.DirectoryPick) []core.Directory {
		if !r.Persist || !r.Write {
			t.Errorf("pick %+v does not ask to keep writing", r)
		}
		return []core.Directory{tree.directory(true)}
	}
	skipIfNoSidebar(t, app)
	app.Press("id:nav-settings")
	app.WaitFor("id:settings-receive-dir", 2*time.Second)
	app.Press("id:settings-receive-dir")
	app.WaitFor("id:settings-receive-dir >> text:Download", 2*time.Second)
	if s := storedSettings(t, app); s.ReceiveFolder != "rw:content://tree/download" || s.ReceiveFolderName != "Download" || s.ReceiveDir != "" {
		t.Fatalf("settings %+v", s)
	}

	p := newPeer(t)
	content := []byte("sent to a picked folder")
	answered := offerFile(p, port, localsend.File{ID: "r1", FileName: "inbox/note.txt", Size: int64(len(content)), FileType: "text/plain"})
	app.WaitFor("id:incoming-dialog", 5*time.Second)
	app.Press("id:incoming-accept")
	a := waitPrepared(t, answered)
	if a.err != nil {
		t.Fatal(a.err)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d%s/upload?sessionId=%s&fileId=r1&token=%s", port, localsend.APIPrefix,
		a.response.SessionID, a.response.Files["r1"])
	res, err := http.Post(url, "application/octet-stream", bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("upload answered %d", res.StatusCode)
	}
	got, err := os.ReadFile(filepath.Join(tree.dir, "inbox", "note.txt"))
	if err != nil || !bytes.Equal(got, content) {
		t.Fatalf("saved %q, %v", got, err)
	}
	if entries, _ := os.ReadDir(filepath.Join(tree.dir, "inbox")); len(entries) != 1 {
		t.Fatalf("the folder holds %d entries, a part file among them", len(entries))
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		app.Advance(20 * time.Millisecond)
		raw, _ := app.Storage().GetItem("history")
		if strings.Contains(raw, `"uri":"content://tree/document/inbox/note.txt"`) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("history %s has no URI for the received file", raw)
		}
	}
}

func TestReopenPickedFolderOnAndroid(t *testing.T) {
	port := freePort(t)
	tree := newDocumentTree(t)
	var asked []string
	app := androidApp(t, settings{Alias: "Test Phone", Port: port, Protocol: localsend.ProtocolHTTP, VerifyChecksums: true, Locale: "en",
		ReceiveFolder: "rw:content://tree/download", ReceiveFolderName: "Download"},
		func(a *nsgotest.App) {
			a.OpenDirectory = func(token string) (core.Directory, error) {
				asked = append(asked, token)
				dir := tree.directory(true)
				// The platform refreshed the grant, as a stale bookmark does.
				dir.Token = "rw:content://tree/download-2"
				return dir, nil
			}
		})
	waitServer(t, port)
	deadline := time.Now().Add(2 * time.Second)
	for storedSettings(t, app).ReceiveFolder != "rw:content://tree/download-2" {
		if time.Now().After(deadline) {
			t.Fatalf("reopened %v, settings %+v", asked, storedSettings(t, app))
		}
		app.Advance(20 * time.Millisecond)
	}
	if len(asked) != 1 || asked[0] != "rw:content://tree/download" {
		t.Fatalf("reopened %v", asked)
	}
	answered := offerFile(newPeer(t), port, localsend.File{ID: "r1", FileName: "note.txt", Size: 4, FileType: "text/plain"})
	app.WaitFor("id:incoming-dialog", 5*time.Second)
	app.Press("id:incoming-accept")
	if a := waitPrepared(t, answered); a.err != nil {
		t.Fatal(a.err)
	}

	skipIfNoSidebar(t, app)
	app.Press("id:nav-settings")
	app.Press("id:settings-reset-folder")
	app.Advance(100 * time.Millisecond)
	if s := storedSettings(t, app); s.ReceiveFolder != "" || s.ReceiveFolderName != "" {
		t.Fatalf("settings after reset %+v", s)
	}
	if len(app.ReleasedDirectories) != 1 || app.ReleasedDirectories[0] != "rw:content://tree/download-2" {
		t.Fatalf("released %v", app.ReleasedDirectories)
	}
}

func TestReceiveIntoLostFolderOnAndroid(t *testing.T) {
	port := freePort(t)
	app := androidApp(t, settings{Alias: "Test Phone", Port: port, Protocol: localsend.ProtocolHTTP, VerifyChecksums: true, Locale: "en",
		ReceiveFolder: "rw:content://tree/gone", ReceiveFolderName: "Gone"},
		func(a *nsgotest.App) {
			a.OpenDirectory = func(string) (core.Directory, error) { return core.Directory{}, errors.New("the grant was revoked") }
		})
	waitServer(t, port)
	p := newPeer(t)
	answered := offerFile(p, port, localsend.File{ID: "r1", FileName: "note.txt", Size: 4, FileType: "text/plain"})
	app.WaitFor("id:incoming-dialog", 5*time.Second)
	app.Press("id:incoming-accept")
	if a := waitPrepared(t, answered); a.status != http.StatusForbidden {
		t.Fatalf("prepare-upload answered %d, %v", a.status, a.err)
	}
	app.WaitFor("text:Hando can no longer save to the chosen folder. Choose it again in Settings.", 2*time.Second)
}

func TestPickUnwritableFolderOnAndroid(t *testing.T) {
	tree := newDocumentTree(t)
	t.Setenv("LOCALSEND_OFFLINE", "1")
	app := androidApp(t, settings{Alias: "Test Phone", Locale: "en"})
	// A runtime without writable grants answers the pick read-only.
	app.PickDirectories = func(nsgotest.DirectoryPick) []core.Directory { return []core.Directory{tree.directory(false)} }
	skipIfNoSidebar(t, app)
	app.Press("id:nav-settings")
	app.Press("id:settings-receive-dir")
	app.WaitFor("text:That folder cannot be used on this platform.", 2*time.Second)
	if s := storedSettings(t, app); s.ReceiveFolder != "" || s.ReceiveDir != "" {
		t.Fatalf("settings %+v", s)
	}
	if len(app.ReleasedDirectories) != 1 {
		t.Fatalf("released %v", app.ReleasedDirectories)
	}
}
