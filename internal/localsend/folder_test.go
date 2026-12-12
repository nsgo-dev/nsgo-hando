package localsend

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rootFolder is a Folder over a folder on disk, as a picked folder of the framework writes through os.Root, and gives each file a URI as an Android document tree does.
type rootFolder struct {
	t    *testing.T
	root *os.Root
	dir  string
}

func newRootFolder(t *testing.T) rootFolder {
	t.Helper()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return rootFolder{t: t, root: root, dir: dir}
}

func (f rootFolder) Stat(name string) (fs.FileInfo, error) {
	return f.root.Stat(filepath.FromSlash(name))
}
func (f rootFolder) Mkdir(name string) error { return f.root.Mkdir(filepath.FromSlash(name), 0o755) }
func (f rootFolder) Create(name string) (io.WriteCloser, error) {
	return f.root.Create(filepath.FromSlash(name))
}
func (f rootFolder) Rename(oldname, newname string) error {
	return f.root.Rename(filepath.FromSlash(oldname), filepath.FromSlash(newname))
}
func (f rootFolder) Remove(name string) error { return f.root.Remove(filepath.FromSlash(name)) }
func (f rootFolder) MediaURI(name string) (string, error) {
	if _, err := f.Stat(name); err != nil {
		return "", err
	}
	return "content://test/" + name, nil
}

// names lists the files below the folder, slash-separated.
func (f rootFolder) names() []string {
	var out []string
	_ = filepath.WalkDir(f.dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(f.dir, path)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}

// failingReader fails after its bytes, as a sender that drops the connection mid-file.
type failingReader struct{ r io.Reader }

func (f failingReader) Read(p []byte) (int, error) {
	n, err := f.r.Read(p)
	if err == io.EOF {
		return n, errors.New("connection reset")
	}
	return n, err
}

func TestPlanReceiveInAvoidsExistingAndDuplicates(t *testing.T) {
	folder := newRootFolder(t)
	if err := os.WriteFile(filepath.Join(folder.dir, "same.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := []File{{ID: "1", FileName: "same.txt"}, {ID: "2", FileName: "SAME.txt"}, {ID: "3", FileName: "folder/same.txt"}, {ID: "4", FileName: "../x.txt"}}
	targets, err := PlanReceiveIn(folder, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"same (1).txt", "SAME (2).txt", "folder/same.txt", "_/x.txt"}
	for i, target := range targets {
		if target.Relative != want[i] || target.Path != "" {
			t.Errorf("target %d = %+v, want %q and no path", i, target, want[i])
		}
	}
}

func TestWriteIntoMakesFoldersAndRenamesPart(t *testing.T) {
	folder := newRootFolder(t)
	content := []byte("into a picked folder")
	written, hash, err := WriteInto(folder, "a/b/file.txt", bytes.NewReader(content), int64(len(content)), nil)
	if err != nil {
		t.Fatal(err)
	}
	if written != int64(len(content)) || hash == "" {
		t.Fatalf("written %d, hash %q", written, hash)
	}
	got, err := os.ReadFile(filepath.Join(folder.dir, "a", "b", "file.txt"))
	if err != nil || !bytes.Equal(got, content) {
		t.Fatalf("saved %q, %v", got, err)
	}
	if names := folder.names(); len(names) != 1 {
		t.Fatalf("folder holds %v", names)
	}
}

func TestWriteIntoRemovesPartOnFailure(t *testing.T) {
	for name, r := range map[string]io.Reader{
		"short":   bytes.NewReader([]byte("1234")),
		"dropped": failingReader{strings.NewReader("12345678")},
	} {
		t.Run(name, func(t *testing.T) {
			folder := newRootFolder(t)
			if _, _, err := WriteInto(folder, "dir/file.bin", r, 8, nil); err == nil {
				t.Fatal("failed write accepted")
			}
			if names := folder.names(); len(names) != 0 {
				t.Fatalf("folder kept %v", names)
			}
		})
	}
}

// receiveOne sends content as name to a receiver that accepts into folder, and returns the session's result and the upload's error.
func receiveOne(t *testing.T, folder Folder, file File, content []byte) (SessionResult, error) {
	t.Helper()
	senderID, receiverID := mustIdentity(t), mustIdentity(t)
	srv, requests, results := startReceiver(t, receiverID, ProtocolHTTP, "", "")
	client := NewClient(senderID)
	defer client.Close()
	self := senderDevice(senderID, ProtocolHTTP)
	at := receiverDevice(srv, receiverID, ProtocolHTTP)
	replied := make(chan PrepareUploadResponse, 1)
	failed := make(chan error, 1)
	go func() {
		answer, err := client.PrepareUpload(context.Background(), at, self, []File{file}, "")
		if err != nil {
			failed <- err
			return
		}
		replied <- answer
	}()
	req := <-requests
	if !req.AcceptInto(folder, nil) {
		t.Fatal("accept refused")
	}
	var answer PrepareUploadResponse
	select {
	case err := <-failed:
		t.Fatalf("prepare: %v", err)
	case answer = <-replied:
	}
	err := client.Upload(context.Background(), at, answer.SessionID, file.ID, answer.Files[file.ID],
		io.NopCloser(bytes.NewReader(content)), int64(len(content)), nil)
	return <-results, err
}

func TestReceiveIntoFolder(t *testing.T) {
	folder := newRootFolder(t)
	content := []byte("hello, picked folder\n")
	result, err := receiveOne(t, folder, testFile("f1", "notes/hello.txt", content), content)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	if result.Status != StatusCompleted || len(result.Files) != 1 {
		t.Fatalf("result %+v", result)
	}
	got := result.Files[0]
	if got.Path != "" || got.Relative != "notes/hello.txt" || got.URI != "content://test/notes/hello.txt" {
		t.Fatalf("received %+v", got)
	}
	saved, err := os.ReadFile(filepath.Join(folder.dir, "notes", "hello.txt"))
	if err != nil || !bytes.Equal(saved, content) {
		t.Fatalf("saved %q, %v", saved, err)
	}
	if names := folder.names(); len(names) != 1 {
		t.Fatalf("folder holds %v", names)
	}
}

func TestReceiveIntoFolderChecksumMismatch(t *testing.T) {
	folder := newRootFolder(t)
	content := []byte("actual")
	file := testFile("f1", "bad.txt", content)
	file.SHA256 = strings.Repeat("0", 64)
	result, err := receiveOne(t, folder, file, content)
	if !errors.Is(err, ErrChecksum) {
		t.Fatalf("upload error %v", err)
	}
	if result.Status != StatusFailed || result.Files[0].URI != "" {
		t.Fatalf("result %+v", result)
	}
	if names := folder.names(); len(names) != 0 {
		t.Fatalf("folder kept %v", names)
	}
}
