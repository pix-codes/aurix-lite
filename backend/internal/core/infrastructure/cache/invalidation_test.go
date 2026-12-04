package cache

import (
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestInvalidationUsers(t *testing.T) {
	newMessage := redis.XMessage{Values: map[string]any{
		"payload": `{"source_user_id":2,"destination_user_id":3}`,
	}}
	source, destination, err := invalidationUsers(newMessage)
	if err != nil || source != 2 || destination != 3 {
		t.Errorf("users = %d/%d err = %v, want 2/3", source, destination, err)
	}

	oldMessage := redis.XMessage{Values: map[string]any{
		"payload": `{"transfer_id":"old","amount_minor":1000}`,
	}}
	source, destination, err = invalidationUsers(oldMessage)
	if err != nil || source != 0 || destination != 0 {
		t.Errorf("old event users = %d/%d err = %v, want 0/0", source, destination, err)
	}
}
