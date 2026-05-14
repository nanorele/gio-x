//go:build linux || openbsd || freebsd || netbsd
// +build linux openbsd freebsd netbsd

package notify

import (
	"github.com/esiqveland/notify"
	dbus "github.com/godbus/dbus/v5"
)

// wrapErr is a minimal wrapping error type used in place of fmt.Errorf("%w").
type wrapErr struct {
	msg string
	err error
}

func (w *wrapErr) Error() string {
	if w.err == nil {
		return w.msg
	}
	return w.msg + ": " + w.err.Error()
}

func (w *wrapErr) Unwrap() error { return w.err }

type dbusNotifier struct {
	notify.Notifier
}

var _ Notifier = (*dbusNotifier)(nil)

func newNotifier() (Notifier, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return nil, &wrapErr{msg: "failed connecting to dbus", err: err}
	}
	notifier, err := notify.New(conn)
	if err != nil {
		return nil, &wrapErr{msg: "failed creating notifier", err: err}
	}
	return &dbusNotifier{
		Notifier: notifier,
	}, nil
}

type dbusNotification struct {
	id uint32
	*dbusNotifier
}

var _ Notification = &dbusNotification{}

func (l *dbusNotifier) CreateNotification(title, text string) (Notification, error) {
	id, err := l.Notifier.SendNotification(notify.Notification{
		Summary: title,
		Body:    text,
	})
	if err != nil {
		return nil, err
	}
	return &dbusNotification{
		id:           id,
		dbusNotifier: l,
	}, nil
}

func (l dbusNotification) Cancel() error {
	_, err := l.dbusNotifier.CloseNotification(l.id)
	return err
}
