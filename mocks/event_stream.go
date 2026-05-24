// Package mocks provides reusable mock implementations of phi-core interfaces
// for use in service unit tests.
package mocks

import (
	"context"
	"sync"

	"github.com/philiaspace/phi-core/event"
)

// MockEventStream is an in-memory implementation of event.Stream that records
// every published envelope. Tests can inspect Published to verify event flow.
//
// It also supports failure injection via PublishErr: if non-nil, Publish
// returns it without recording the envelope.
type MockEventStream struct {
	mu         sync.Mutex
	Published  []event.Envelope
	PublishErr error
	handlers   map[string][]func(event.Envelope) error
}

// NewMockEventStream constructs an empty mock stream.
func NewMockEventStream() *MockEventStream {
	return &MockEventStream{
		handlers: make(map[string][]func(event.Envelope) error),
	}
}

// Publish records the envelope (or returns PublishErr if configured).
func (m *MockEventStream) Publish(ctx context.Context, envelope event.Envelope) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.PublishErr != nil {
		return m.PublishErr
	}
	m.Published = append(m.Published, envelope)
	// Fan out to any subscribers (useful for testing projectors).
	for _, h := range m.handlers[envelope.EventType] {
		if err := h(envelope); err != nil {
			return err
		}
	}
	return nil
}

// Subscribe registers a handler for a given topic. Useful for testing
// in-process event subscribers like activity projectors.
func (m *MockEventStream) Subscribe(ctx context.Context, topic string, handler func(event.Envelope) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.handlers[topic] = append(m.handlers[topic], handler)
	return nil
}

// Close is a no-op.
func (m *MockEventStream) Close() error { return nil }

// PublishedTypes returns the event types of all recorded envelopes, in order.
func (m *MockEventStream) PublishedTypes() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	types := make([]string, 0, len(m.Published))
	for _, e := range m.Published {
		types = append(types, e.EventType)
	}
	return types
}

// Reset clears recorded envelopes (useful between sub-tests).
func (m *MockEventStream) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Published = nil
	m.PublishErr = nil
}
