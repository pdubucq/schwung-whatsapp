package sender

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
)

// TempPrefix names the transient encrypted upload files staged in the module
// directory while a send is in progress.
const TempPrefix = ".upload-"

// Client is the subset of the whatsmeow client needed to send a file.
type Client interface {
	UploadReader(ctx context.Context, plaintext io.Reader, tempFile io.ReadWriteSeeker, appInfo whatsmeow.MediaType) (whatsmeow.UploadResponse, error)
	SendMessage(ctx context.Context, to types.JID, message *waE2E.Message, extra ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error)
}

// SendFrom validates path inside root, streams it through WhatsApp's upload
// (staging the encrypted copy in tmpDir so memory use stays constant) and
// sends it to to.
func SendFrom(ctx context.Context, cli Client, to types.JID, root, tmpDir, path string) error {
	resolved, err := ValidatePath(root, path)
	if err != nil {
		return err
	}
	src, err := os.Open(resolved)
	if err != nil {
		return fmt.Errorf("cannot open file: %w", err)
	}
	defer src.Close()

	temp, err := os.CreateTemp(tmpDir, TempPrefix+"*")
	if err != nil {
		return fmt.Errorf("cannot create upload temp file: %w", err)
	}
	tempName := temp.Name()
	defer func() {
		_ = temp.Close()
		_ = os.Remove(tempName)
	}()

	kind := KindForPath(resolved)
	upload, err := cli.UploadReader(ctx, src, temp, MediaTypeForKind(kind))
	if err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}
	msg := BuildMessage(kind, filepath.Base(resolved), MimeTypeForPath(resolved), upload)
	if _, err := cli.SendMessage(ctx, to, msg); err != nil {
		return fmt.Errorf("send failed: %w", err)
	}
	return nil
}

// CleanTemp removes leftover upload temp files from a previous run.
func CleanTemp(dir string) {
	matches, _ := filepath.Glob(filepath.Join(dir, TempPrefix+"*"))
	for _, m := range matches {
		_ = os.Remove(m)
	}
}
