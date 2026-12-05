package web

import "testing"

// TestBuildAllowedHostsLoopbackAndConcreteBind 验证默认回环与具体 IP 绑定：只放行
// 回环名与该绑定地址，其余 Host 一律拒绝（DNS rebinding 的 Host 是攻击者域名）。
func TestBuildAllowedHostsLoopbackAndConcreteBind(t *testing.T) {
	loop := buildAllowedHosts("127.0.0.1:8765")
	for _, host := range []string{"127.0.0.1", "localhost", "::1"} {
		if !loop[host] {
			t.Fatalf("loopback bind must allow %q", host)
		}
	}
	if loop["evil.example.com"] {
		t.Fatal("loopback bind must not allow an arbitrary host")
	}

	concrete := buildAllowedHosts("192.168.1.10:8765")
	if !concrete["192.168.1.10"] {
		t.Fatal("concrete bind must allow its own host")
	}
	if concrete["192.168.1.11"] {
		t.Fatal("concrete bind must not allow a neighbouring address")
	}
}

// TestBuildAllowedHostsWildcard 验证通配监听不再把局域网访问全部 403，同时仍然
// 不信任任意 Host。
func TestBuildAllowedHostsWildcard(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:8765", ":8765", "[::]:8765"} {
		hosts := buildAllowedHosts(addr)
		if !hosts["127.0.0.1"] || !hosts["localhost"] {
			t.Fatalf("%s: wildcard bind must keep loopback access", addr)
		}
		if hosts["evil.example.com"] {
			t.Fatalf("%s: wildcard bind must not allow an arbitrary host", addr)
		}
	}
}

// TestHostAllowedFallsBackBeforeRun 验证 Run 之前（测试或嵌入调用）仍按最严格规则
// 判定，不会因为允许集合为空而放开所有 Host。
func TestHostAllowedFallsBackBeforeRun(t *testing.T) {
	s := &Server{listenHost: "127.0.0.1"}
	if !s.hostAllowed("127.0.0.1:8765") || !s.hostAllowed("localhost:8765") {
		t.Fatal("loopback hosts must be allowed before Run")
	}
	if s.hostAllowed("evil.example.com:8765") {
		t.Fatal("foreign host must be rejected before Run")
	}
}
