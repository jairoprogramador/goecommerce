package idempotency

import (
	"testing"
	"time"
)

func TestServiceGetSet(t *testing.T) {
	svc := NewService()
	key := "test-key-123"
	statusCode := 201
	body := []byte(`{"id":"abc","total":100}`)

	_, exists := svc.Get(key)
	if exists {
		t.Error("esperado que no exista la clave")
	}

	svc.Set(key, statusCode, body)

	resp, exists := svc.Get(key)
	if !exists {
		t.Fatal("esperado que exista la clave")
	}
	if resp.StatusCode != statusCode {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, statusCode)
	}
	if string(resp.Body) != string(body) {
		t.Errorf("Body = %s, want %s", string(resp.Body), string(body))
	}
}

func TestServiceExpiration(t *testing.T) {
	svc := NewServiceWithTTL(100 * time.Millisecond)
	key := "expired-key"
	svc.Set(key, 201, []byte("test"))

	_, exists := svc.Get(key)
	if !exists {
		t.Fatal("esperado que exista la clave")
	}

	time.Sleep(150 * time.Millisecond)

	_, exists = svc.Get(key)
	if exists {
		t.Error("esperado que la clave haya expirado")
	}
}

func TestServiceConcurrentAccess(t *testing.T) {
	svc := NewService()
	key := "concurrent-key"

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			svc.Set(key, 201, []byte(`{"id":"test"}`))
			done <- true
		}(i)
	}
	for i := 0; i < 10; i++ {
		<-done
	}

	_, exists := svc.Get(key)
	if !exists {
		t.Error("esperado que exista la clave después de escrituras concurrentes")
	}
}
