package main

import "testing"

func TestPushEndpointValidation(t *testing.T) {
	good := []string{
		"https://fcm.googleapis.com/fcm/send/example",
		"https://updates.push.services.mozilla.com/wpush/v2/example",
		"https://web.push.apple.com/Qexample",
		"https://example.notify.windows.com/?token=example",
	}
	for _, s := range good {
		if !validPushEndpoint(s) {
			t.Errorf("expected valid: %s", s)
		}
	}
	bad := []string{
		"http://fcm.googleapis.com/test", "https://localhost/test",
		"https://127.0.0.1/test", "https://fcm.googleapis.com.evil.example/test",
		"https://user:pass@fcm.googleapis.com/test", "https://fcm.googleapis.com:444/test",
		"https://evil.example/test", "file:///etc/passwd",
	}
	for _, s := range bad {
		if validPushEndpoint(s) {
			t.Errorf("expected invalid: %s", s)
		}
	}
}
