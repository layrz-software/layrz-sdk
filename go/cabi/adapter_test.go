package main

import "testing"

func TestPerformRoundTrip(t *testing.T) {
	tests := []struct{ in, want string }{
		{`{"script": "GET_PARAM('temp') * 0.1", "payload": {"temp": 215}}`, `21.5`},
		{`{"script": "VERSION()", "sdk_version": "4.35.0"}`, `"LCL 4.35.0 - Layrz SDK Runtime"`},
		{`{"script": "1/0"}`, `"Invalid arguments - division by zero"`},
		{`not json`, `"Invalid arguments - Expecting value: char 0"`},
		{``, `"Invalid arguments - Expecting value: char 0"`},
		{`[]`, `"Invalid arguments - request must be a JSON object"`},
	}
	for _, tc := range tests {
		if got := perform([]byte(tc.in)); got != tc.want {
			t.Errorf("perform(%q) = %s, want %s", tc.in, got, tc.want)
		}
	}
}
