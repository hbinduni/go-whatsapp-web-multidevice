package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"sync"
	"time"

	domainApp "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/app"
	pkgError "github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/error"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"
)

type phoneClient interface {
	pairingClient
	PairPhone(context.Context, string, bool, whatsmeow.PairClientType, string) (string, error)
}

// The event handler only signals the worker. Calling PairPhone from a
// WhatsMeow callback can block the connection that must deliver its reply.
type phonePairingSession struct {
	id       string
	ctx      context.Context
	cancel   context.CancelFunc
	request  chan struct{}
	initial  chan struct{}
	done     chan struct{}
	mu       sync.Mutex
	response domainApp.PhonePairResponse
}

func (m *qrPairingManager) loginPhone(ctx context.Context, phone string, getClient func() phoneClient) (domainApp.PhonePairResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var empty domainApp.PhonePairResponse
	client := getClient()
	if client == nil {
		return empty, pkgError.ErrWaCLI
	}
	if client.HasSession() {
		return empty, pkgError.ErrAlreadyLoggedIn
	}
	m.stopLocked()
	if client.HasSession() {
		return empty, pkgError.ErrAlreadyLoggedIn
	}
	client.Disconnect()
	// The code and QR share the same 160-second WhatsApp linking window.
	lifetime, cancel := context.WithTimeout(context.Background(), 160*time.Second)
	s := &phonePairingSession{
		ctx: lifetime, cancel: cancel, id: rand.Text(),
		request: make(chan struct{}, 1), initial: make(chan struct{}), done: make(chan struct{}),
		response: domainApp.PhonePairResponse{Status: "waiting"},
	}
	handler := client.AddEventHandler(s.handle)
	if err := client.Connect(); err != nil {
		cancel()
		client.RemoveEventHandler(handler)
		return empty, err
	}
	m.phone = s
	// Fiber can reuse the request buffer as soon as the first response is sent.
	go s.run(client, handler, strings.Clone(phone))
	wait, cancelWait := context.WithTimeout(ctx, 20*time.Second)
	defer cancelWait()
	select {
	case <-wait.Done():
		m.stopLocked()
		return empty, wait.Err()
	case <-s.done:
		m.stopLocked()
		return empty, errors.New("phone pairing failed, request a new code")
	case <-s.initial:
		result := s.snapshot()
		result.PairSessionID = s.id
		return result, nil
	}
}

func (m *qrPairingManager) phoneStatus(id string) (domainApp.PhonePairResponse, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.phone == nil || m.phone.id != id {
		return domainApp.PhonePairResponse{}, false
	}
	return m.phone.snapshot(), true
}

func (s *phonePairingSession) snapshot() domainApp.PhonePairResponse {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.response
}

func (s *phonePairingSession) handle(evt any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx.Err() != nil {
		return
	}
	switch event := evt.(type) {
	case *events.QR:
		if s.response.Status != "waiting" {
			return
		}
	case *events.PairCodeRefresh:
		if event.ForceManualRefresh {
			s.response = domainApp.PhonePairResponse{Status: "manual_refresh"}
			s.cancel()
			return
		}
		if s.response.Status != "ready" {
			return
		}
	case *events.PairSuccess, *events.Connected:
		s.response = domainApp.PhonePairResponse{Status: "paired"}
		s.cancel()
		return
	case *events.PairError, *events.Disconnected, *events.ConnectFailure, *events.LoggedOut,
		*events.TemporaryBan, *events.ClientOutdated, *events.PairPasskeyRequest, *events.PairPasskeyError:
		s.response = domainApp.PhonePairResponse{Status: "failed"}
		s.cancel()
		return
	default:
		return
	}
	// One outstanding request at a time. Retire the old code immediately.
	s.response = domainApp.PhonePairResponse{Status: "refreshing"}
	s.request <- struct{}{}
}

func (s *phonePairingSession) run(client phoneClient, handler uint32, phone string) {
	defer func() {
		s.cancel()
		client.RemoveEventHandler(handler)
		s.mu.Lock()
		if s.response.Status == "waiting" || s.response.Status == "refreshing" || s.response.Status == "ready" {
			s.response = domainApp.PhonePairResponse{Status: "expired"}
		}
		paired := s.response.Status == "paired"
		s.mu.Unlock()
		if !paired && !client.HasSession() {
			client.Disconnect()
		}
		close(s.done)
	}()
	initial := true
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-s.request:
			if s.ctx.Err() != nil {
				return
			}
			request, cancel := context.WithTimeout(s.ctx, 20*time.Second)
			code, err := client.PairPhone(request, phone, initial, whatsmeow.PairClientChrome, "Chrome (Linux)")
			cancel()
			s.mu.Lock()
			if s.ctx.Err() != nil {
				s.mu.Unlock()
				return
			}
			if err != nil || code == "" {
				s.response = domainApp.PhonePairResponse{Status: "failed"}
				s.cancel()
				s.mu.Unlock()
				return
			}
			s.response = domainApp.PhonePairResponse{Status: "ready", PairCode: code}
			if initial {
				initial = false
				close(s.initial)
			}
			s.mu.Unlock()
		}
	}
}
