package sender

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
)

type fakeClient struct {
	uploaded    []byte
	mediaType   whatsmeow.MediaType
	tempUsed    bool
	sentTo      types.JID
	sentMessage *waE2E.Message
	uploadErr   error
	sendErr     error
}

func (f *fakeClient) UploadReader(ctx context.Context, plaintext io.Reader, tempFile io.ReadWriteSeeker, appInfo whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
	if f.uploadErr != nil {
		return whatsmeow.UploadResponse{}, f.uploadErr
	}
	data, err := io.ReadAll(plaintext)
	if err != nil {
		return whatsmeow.UploadResponse{}, err
	}
	f.uploaded = data
	f.mediaType = appInfo
	f.tempUsed = tempFile != nil
	return whatsmeow.UploadResponse{
		URL:           "https://example.test/media",
		DirectPath:    "/direct",
		MediaKey:      []byte("key"),
		FileEncSHA256: []byte("enc"),
		FileSHA256:    []byte("sha"),
		FileLength:    uint64(len(data)),
	}, nil
}

func (f *fakeClient) SendMessage(ctx context.Context, to types.JID, message *waE2E.Message, extra ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
	if f.sendErr != nil {
		return whatsmeow.SendResponse{}, f.sendErr
	}
	f.sentTo = to
	f.sentMessage = message
	return whatsmeow.SendResponse{}, nil
}

func TestSendFromStreamsUploadAndSendsDocument(t *testing.T) {
	root := t.TempDir()
	tmpDir := t.TempDir()
	file := filepath.Join(root, "My Song (final).pdf")
	writeTestFile(t, file, "pdf bytes")

	fake := &fakeClient{}
	to := types.NewJID("491701234567", types.DefaultUserServer)

	if err := SendFrom(context.Background(), fake, to, root, tmpDir, file); err != nil {
		t.Fatalf("SendFrom: %v", err)
	}
	if string(fake.uploaded) != "pdf bytes" {
		t.Errorf("uploaded bytes = %q", fake.uploaded)
	}
	if !fake.tempUsed {
		t.Error("upload was not given a temp file")
	}
	if fake.mediaType != whatsmeow.MediaDocument {
		t.Errorf("upload media type = %v, want document", fake.mediaType)
	}
	if fake.sentTo != to {
		t.Errorf("sent to %v, want %v", fake.sentTo, to)
	}
	if fake.sentMessage == nil || fake.sentMessage.DocumentMessage == nil {
		t.Fatal("document message not sent")
	}
	if fileName := fake.sentMessage.DocumentMessage.GetFileName(); fileName != "My Song (final).pdf" {
		t.Errorf("fileName = %q", fileName)
	}
	if mime := fake.sentMessage.DocumentMessage.GetMimetype(); mime != "application/pdf" {
		t.Errorf("mimetype = %q", mime)
	}
	leftovers, _ := filepath.Glob(filepath.Join(tmpDir, TempPrefix+"*"))
	if len(leftovers) != 0 {
		t.Errorf("temp files left behind: %v", leftovers)
	}
}

func TestSendFromAudioIsNotVoiceNote(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "bounce.wav")
	writeTestFile(t, file, "RIFF")

	fake := &fakeClient{}
	to := types.NewJID("491701234567", types.DefaultUserServer)

	if err := SendFrom(context.Background(), fake, to, root, t.TempDir(), file); err != nil {
		t.Fatalf("SendFrom: %v", err)
	}
	if fake.mediaType != whatsmeow.MediaAudio {
		t.Errorf("upload media type = %v, want audio", fake.mediaType)
	}
	if fake.sentMessage == nil || fake.sentMessage.AudioMessage == nil {
		t.Fatal("audio message not sent")
	}
	if ptt := fake.sentMessage.AudioMessage.PTT; ptt == nil || *ptt {
		t.Errorf("PTT = %v, want explicit false", ptt)
	}
}

func TestSendFromRejectsPathOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.txt")
	writeTestFile(t, outside, "secret")

	fake := &fakeClient{}
	to := types.NewJID("491701234567", types.DefaultUserServer)

	err := SendFrom(context.Background(), fake, to, root, t.TempDir(), outside)
	if !errors.Is(err, ErrOutsideRoot) {
		t.Fatalf("error = %v, want %v", err, ErrOutsideRoot)
	}
	if fake.uploaded != nil || fake.sentMessage != nil {
		t.Error("client was called for a rejected path")
	}
}

func TestSendFromPropagatesUploadErrorAndCleansTemp(t *testing.T) {
	root := t.TempDir()
	tmpDir := t.TempDir()
	file := filepath.Join(root, "photo.jpg")
	writeTestFile(t, file, "jpeg")

	fake := &fakeClient{uploadErr: errors.New("boom")}
	to := types.NewJID("491701234567", types.DefaultUserServer)

	err := SendFrom(context.Background(), fake, to, root, tmpDir, file)
	if err == nil || !strings.Contains(err.Error(), "upload failed") {
		t.Fatalf("error = %v, want upload failure", err)
	}
	if fake.sentMessage != nil {
		t.Error("message was sent after a failed upload")
	}
	leftovers, _ := filepath.Glob(filepath.Join(tmpDir, TempPrefix+"*"))
	if len(leftovers) != 0 {
		t.Errorf("temp files left behind: %v", leftovers)
	}
}

func TestSendFromPropagatesSendError(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "photo.jpg")
	writeTestFile(t, file, "jpeg")

	fake := &fakeClient{sendErr: errors.New("offline")}
	to := types.NewJID("491701234567", types.DefaultUserServer)

	err := SendFrom(context.Background(), fake, to, root, t.TempDir(), file)
	if err == nil || !strings.Contains(err.Error(), "send failed") {
		t.Fatalf("error = %v, want send failure", err)
	}
}

func TestCleanTempRemovesLeftoversOnly(t *testing.T) {
	dir := t.TempDir()
	stale := filepath.Join(dir, TempPrefix+"123")
	keep := filepath.Join(dir, "state.json")
	for _, p := range []string{stale, keep} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	CleanTemp(dir)

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale temp file was not removed: %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Errorf("unrelated file was removed: %v", err)
	}
}
