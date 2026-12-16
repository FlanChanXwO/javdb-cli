package signature

import "testing"

func TestSignGolden(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	cases := []struct {
		name   string
		id     string
		secret string
		method string
		path   string
		query  string
		body   []byte
		ts     int64
		nonce  string
		want   string
	}{
		{
			name: "request", id: "zgderkluz0.testdevice", secret: secret, method: "GET",
			path: "/api/v1/movies/EbQDbA/reviews", query: "limit=1&page=1&sort_by=hotly",
			ts: 1784134914, nonce: "abcdefghijklmnop",
			want: "dc76b723bf1ae315f1e4a10fa6641f8e48a97552fb1988f2262c9673e34fe93e",
		},
		{
			name: "form", id: "dev-1", secret: "secret", method: "POST",
			path: "/api/v1/sessions", body: []byte("username=fixture&password=pw"),
			ts: 1784134914, nonce: "0123456789abcdef",
			want: "e0fe1b8fff2cdaf0d32563087324868ebca0e243caae795bf7a9a7bec70a69d5",
		},
		{
			name: "register", id: AppKeyID, secret: AppKey, method: "POST",
			path: "/api/v2/devices", ts: 1784134914, nonce: "abcdefghijklmnop",
			want: "46a2d29d2c75c50bb24ab8e1aad8409427f767863d61a2e4a442013c379a0f07",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Sign(tc.id, tc.secret, tc.method, tc.path, tc.query, tc.body, tc.ts, tc.nonce); got != tc.want {
				t.Fatalf("Sign() = %q, want %q", got, tc.want)
			}
		})
	}
}
