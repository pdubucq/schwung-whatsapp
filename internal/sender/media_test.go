package sender

import (
	"testing"

	"go.mau.fi/whatsmeow"
)

func TestKindForPath(t *testing.T) {
	cases := map[string]Kind{
		"/x/photo.jpg":   KindImage,
		"/x/photo.JPEG":  KindImage,
		"/x/photo.png":   KindImage,
		"/x/photo.webp":  KindImage,
		"/x/song.mp3":    KindAudio,
		"/x/song.m4a":    KindAudio,
		"/x/song.ogg":    KindAudio,
		"/x/song.opus":   KindAudio,
		"/x/song.wav":    KindAudio,
		"/x/song.aac":    KindAudio,
		"/x/clip.mp4":    KindVideo,
		"/x/clip.MOV":    KindVideo,
		"/x/doc.pdf":     KindDocument,
		"/x/song.flac":   KindDocument,
		"/x/noext":       KindDocument,
		"/x/archive.zip": KindDocument,
	}
	for path, want := range cases {
		if got := KindForPath(path); got != want {
			t.Errorf("KindForPath(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestMimeTypeForPath(t *testing.T) {
	cases := map[string]string{
		"/x/a.jpg": "image/jpeg",
		"/x/a.png": "image/png",
		"/x/a.mp3": "audio/mpeg",
		"/x/a.wav": "audio/wav",
		"/x/a.mp4": "video/mp4",
		"/x/a.mov": "video/quicktime",
		"/x/a.pdf": "application/pdf",
		"/x/a.bin": "application/octet-stream",
		"/x/a":     "application/octet-stream",
		"/x/a.WAV": "audio/wav",
	}
	for path, want := range cases {
		if got := MimeTypeForPath(path); got != want {
			t.Errorf("MimeTypeForPath(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestMediaTypeForKind(t *testing.T) {
	cases := map[Kind]whatsmeow.MediaType{
		KindImage:    whatsmeow.MediaImage,
		KindAudio:    whatsmeow.MediaAudio,
		KindVideo:    whatsmeow.MediaVideo,
		KindDocument: whatsmeow.MediaDocument,
	}
	for kind, want := range cases {
		if got := MediaTypeForKind(kind); got != want {
			t.Errorf("MediaTypeForKind(%v) = %v, want %v", kind, got, want)
		}
	}
}

func TestBuildMessage(t *testing.T) {
	up := whatsmeow.UploadResponse{
		URL:           "https://mmg.whatsapp.net/x",
		DirectPath:    "/v/t62/x",
		MediaKey:      []byte{1, 2, 3},
		FileEncSHA256: []byte{4, 5},
		FileSHA256:    []byte{6, 7},
		FileLength:    1234,
	}

	t.Run("image", func(t *testing.T) {
		msg := BuildMessage(KindImage, "photo.jpg", "image/jpeg", up)
		im := msg.ImageMessage
		if im == nil {
			t.Fatal("ImageMessage is nil")
		}
		if msg.AudioMessage != nil || msg.VideoMessage != nil || msg.DocumentMessage != nil {
			t.Error("unexpected sibling message set")
		}
		if im.GetURL() != up.URL || im.GetDirectPath() != up.DirectPath {
			t.Errorf("upload URLs not copied: %q %q", im.GetURL(), im.GetDirectPath())
		}
		if im.GetMimetype() != "image/jpeg" || im.GetFileLength() != 1234 {
			t.Errorf("mimetype/length = %q/%d", im.GetMimetype(), im.GetFileLength())
		}
		if string(im.MediaKey) != string(up.MediaKey) || string(im.FileEncSHA256) != string(up.FileEncSHA256) || string(im.FileSHA256) != string(up.FileSHA256) {
			t.Error("upload keys not copied")
		}
	})

	t.Run("audio is not a voice note", func(t *testing.T) {
		msg := BuildMessage(KindAudio, "song.mp3", "audio/mpeg", up)
		am := msg.AudioMessage
		if am == nil {
			t.Fatal("AudioMessage is nil")
		}
		if am.PTT == nil || am.GetPTT() {
			t.Errorf("PTT = %v, want explicit false", am.PTT)
		}
		if am.GetMimetype() != "audio/mpeg" {
			t.Errorf("mimetype = %q", am.GetMimetype())
		}
	})

	t.Run("video", func(t *testing.T) {
		msg := BuildMessage(KindVideo, "clip.mp4", "video/mp4", up)
		if msg.VideoMessage == nil {
			t.Fatal("VideoMessage is nil")
		}
		if msg.VideoMessage.GetMimetype() != "video/mp4" {
			t.Errorf("mimetype = %q", msg.VideoMessage.GetMimetype())
		}
	})

	t.Run("document keeps filename", func(t *testing.T) {
		msg := BuildMessage(KindDocument, "My Song (final!).pdf", "application/pdf", up)
		dm := msg.DocumentMessage
		if dm == nil {
			t.Fatal("DocumentMessage is nil")
		}
		if dm.GetFileName() != "My Song (final!).pdf" {
			t.Errorf("FileName = %q", dm.GetFileName())
		}
		if dm.GetMimetype() != "application/pdf" {
			t.Errorf("Mimetype = %q", dm.GetMimetype())
		}
	})
}
