package store

import (
	"context"
	"errors"

	wastore "go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

// ErrAppStateSyncDisabled is returned to whatsmeow for every app-state
// version lookup so automatic app-state sync stops before it downloads
// anything. This tool only sends files; chat/contact app state is not needed.
var ErrAppStateSyncDisabled = errors.New("app state sync disabled")

// appStateSyncDisabled wraps whatsmeow's AppState store. whatsmeow fetches
// app state automatically after pairing (key share) and on every server sync
// notification; a failing version lookup aborts each fetch before any
// network request or storage happens.
type appStateSyncDisabled struct {
	wastore.AppStateStore
}

func (appStateSyncDisabled) GetAppStateVersion(ctx context.Context, name string) (uint64, [128]byte, error) {
	return 0, [128]byte{}, ErrAppStateSyncDisabled
}

// discardContacts is a ContactStore that persists nothing. Without it, the
// contacts snapshot of an app-state full sync and push names from history
// sync / received messages would be written to the session database.
type discardContacts struct{}

func (discardContacts) PutPushName(ctx context.Context, user types.JID, pushName string) (bool, string, error) {
	return false, "", nil
}

func (discardContacts) PutBusinessName(ctx context.Context, user types.JID, businessName string) (bool, string, error) {
	return false, "", nil
}

func (discardContacts) PutContactName(ctx context.Context, user types.JID, fullName, firstName string) error {
	return nil
}

func (discardContacts) PutAllContactNames(ctx context.Context, contacts []wastore.ContactEntry) error {
	return nil
}

func (discardContacts) PutManyRedactedPhones(ctx context.Context, entries []wastore.RedactedPhoneEntry) error {
	return nil
}

func (discardContacts) GetContact(ctx context.Context, user types.JID) (types.ContactInfo, error) {
	return types.ContactInfo{}, nil
}

func (discardContacts) GetAllContacts(ctx context.Context) (map[types.JID]types.ContactInfo, error) {
	return nil, nil
}

// MinimizeDeviceData restricts a device store to what sending needs: contact
// names are discarded and automatic app-state sync is disabled. A fresh
// session never accumulates contact data, and an existing one stops syncing.
func MinimizeDeviceData(device *wastore.Device) {
	if device == nil {
		return
	}
	device.Contacts = discardContacts{}
	if device.AppState != nil {
		device.AppState = appStateSyncDisabled{AppStateStore: device.AppState}
	}
}
