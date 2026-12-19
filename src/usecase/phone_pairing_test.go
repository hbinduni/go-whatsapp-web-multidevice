package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"
)

type phonePeer struct {
	pairingPeer
	pushes    []bool
	onRefresh func(context.Context) (string, error)
}

func (p *phonePeer) PairPhone(ctx context.Context, phone string, notify bool, _ whatsmeow.PairClientType, _ string) (string, error) {
	if phone != "123456789" {
		return "", errors.New("unexpected phone")
	}
	p.pushes = append(p.pushes, notify)
	if len(p.pushes) == 1 {
		return "AAAA-BBBB", nil
	}
	if p.onRefresh != nil {
		return p.onRefresh(ctx)
	}
	return "CCCC-DDDD", nil
}

func TestPhonePairingRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &qrPairingManager{}
		p := &phonePeer{}
		defer m.stopLocked()
		start, err := m.loginPhone(t.Context(), "123456789", func() phoneClient { return p })
		if err != nil || start.PairCode != "AAAA-BBBB" || start.PairSessionID == "" {
			t.Fatalf("bad initial response: %v", err)
		}
		if _, ok := m.phoneStatus("different"); ok {
			t.Fatal("accepted another session")
		}
		p.emit(&events.PairCodeRefresh{})
		synctest.Wait()
		for range 3 {
			status, ok := m.phoneStatus(start.PairSessionID)
			if !ok || status.PairCode != "CCCC-DDDD" || status.Status != "ready" {
				t.Fatal("rotation unavailable")
			}
		}
		if !reflect.DeepEqual(p.pushes, []bool{true, false}) || p.connections() != 1 {
			t.Fatal("refresh reconnected or sent another push")
		}
		p.emit(&events.PairCodeRefresh{ForceManualRefresh: true})
		p.emit(&events.PairCodeRefresh{})
		synctest.Wait()
		status, ok := m.phoneStatus(start.PairSessionID)
		if !ok || status.PairCode != "" || status.Status != "manual_refresh" || len(p.pushes) != 2 || p.handler != nil {
			t.Fatal("manual refresh must retire code and halt automatic refreshes")
		}
		retry, err := m.loginPhone(t.Context(), "123456789", func() phoneClient { return p })
		if err != nil || retry.PairSessionID == start.PairSessionID {
			t.Fatal("manual retry must start new session")
		}
		if _, ok := m.phoneStatus(start.PairSessionID); ok {
			t.Fatal("previous session could read new code")
		}
		p.emit(&events.PairSuccess{})
		synctest.Wait()
		status, _ = m.phoneStatus(retry.PairSessionID)
		if status.Status != "paired" || status.PairCode != "" || p.handler != nil {
			t.Fatal("pair success left active code")
		}
	})
}

func TestPhonePairingStops(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		event      any
	}{
		{"expiry", "expired", nil},
		{"disconnect", "failed", &events.Disconnected{}},
		{"error", "failed", &events.PairError{}},
		{"refresh failure", "failed", &events.PairCodeRefresh{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				m := &qrPairingManager{}
				p := &phonePeer{onRefresh: func(context.Context) (string, error) { return "", errors.New("failed") }}
				defer m.stopLocked()
				start, err := m.loginPhone(t.Context(), "123456789", func() phoneClient { return p })
				if err != nil {
					t.Fatal(err)
				}
				if tc.event == nil {
					time.Sleep(161 * time.Second)
				} else {
					p.emit(tc.event)
				}
				synctest.Wait()
				status, ok := m.phoneStatus(start.PairSessionID)
				if !ok || status.Status != tc.want || status.PairCode != "" || p.handler != nil {
					t.Fatalf("unexpected state %q", status.Status)
				}
			})
		})
	}
}

func TestPhonePairingCancelInflightRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &qrPairingManager{}
		p := &phonePeer{onRefresh: func(ctx context.Context) (string, error) { <-ctx.Done(); return "LATE-CODE", nil }}
		start, err := m.loginPhone(t.Context(), "123456789", func() phoneClient { return p })
		if err != nil {
			t.Fatal(err)
		}
		p.emit(&events.PairCodeRefresh{})
		p.emit(&events.PairCodeRefresh{})
		synctest.Wait()
		status, _ := m.phoneStatus(start.PairSessionID)
		if status.Status != "refreshing" || status.PairCode != "" {
			t.Fatal("stale code during refresh")
		}
		m.stopLocked()
		if _, ok := m.phoneStatus(start.PairSessionID); ok || p.handler != nil || len(p.pushes) != 2 {
			t.Fatal("refresh survived cancellation or ran twice")
		}
	})
}

func TestPhonePairingSwitchesToAndFromQR(t *testing.T) {
	m, _ := qrTestManager(t)
	p := &phonePeer{}
	qr := func() pairingClient { return p }
	if _, err := m.login(t.Context(), qr); err != nil {
		t.Fatal(err)
	}
	first, err := m.loginPhone(t.Context(), "123456789", func() phoneClient { return p })
	if err != nil || m.session != nil || first.PairCode == "" {
		t.Fatalf("phone did not replace QR session: %v", err)
	}
	if _, err = m.login(t.Context(), qr); err != nil {
		t.Fatal(err)
	}
	p.emit(&events.PairCodeRefresh{})
	if _, ok := m.phoneStatus(first.PairSessionID); ok || m.phone != nil || len(p.pushes) != 1 {
		t.Fatal("phone session survived switch to QR")
	}
}
