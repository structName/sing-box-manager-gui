package builder

import (
	"testing"

	"github.com/structName/sing-box-manager-gui/internal/storage"
)

func TestBuildThreeHopMixedProtocolChainDetourOrderAndRawNodeIsolation(t *testing.T) {
	nodes := []storage.Node{
		{
			Tag:        "hop0-vless",
			Type:       "vless",
			Server:     "edge.example.com",
			ServerPort: 443,
			Country:    "HK",
			Extra: map[string]interface{}{
				"uuid": "11111111-1111-4111-8111-111111111111",
				"flow": "xtls-rprx-vision",
				"tls": map[string]interface{}{
					"enabled":     true,
					"server_name": "www.microsoft.com",
					"reality": map[string]interface{}{
						"enabled":    true,
						"public_key": "gUL70jxK5gzi-stwsJKexC8HLM9zK3UI8mHgK24iVFo",
						"short_id":   "01234567",
					},
				},
			},
		},
		{
			Tag:        "hop1-trojan",
			Type:       "trojan",
			Server:     "relay.example.com",
			ServerPort: 8443,
			Country:    "JP",
			Extra: map[string]interface{}{
				"password": "trojan-secret",
				"tls": map[string]interface{}{
					"enabled":     true,
					"server_name": "relay.example.com",
				},
				"transport": map[string]interface{}{
					"type": "ws",
					"path": "/relay",
				},
			},
		},
		{
			Tag:        "hop2-socks",
			Type:       "socks5",
			Server:     "198.51.100.20",
			ServerPort: 1080,
			Country:    "US",
			Extra: map[string]interface{}{
				"username":     "alice",
				"password":     "pw",
				"udp_over_tcp": true,
			},
		},
	}

	chain := storage.ProxyChain{
		ID:      "chain-3hop-mixed",
		Name:    "tri-mixed",
		Enabled: true,
		Nodes:   []string{"hop0-vless", "hop1-trojan", "hop2-socks"},
	}

	b := NewConfigBuilder(&storage.Settings{FinalOutbound: "Proxy"}, nodes, nil, nil, []storage.ProxyChain{chain})
	validated, err := b.BuildValidatedJSON(nil)
	if err != nil {
		t.Fatalf("BuildValidatedJSON() error = %v", err)
	}
	if len(validated.SkippedNodes) != 0 || len(validated.SkippedChains) != 0 {
		t.Fatalf("unexpected skips: nodes=%#v chains=%#v", validated.SkippedNodes, validated.SkippedChains)
	}

	cfg, err := b.Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	byTag := make(map[string]Outbound, len(cfg.Outbounds))
	for _, ob := range cfg.Outbounds {
		tag, _ := ob["tag"].(string)
		if tag == "" {
			continue
		}
		if _, dup := byTag[tag]; dup {
			t.Fatalf("duplicate outbound tag %q", tag)
		}
		byTag[tag] = ob
	}

	hop0Tag := storage.GenerateChainNodeCopyTag("tri-mixed", "hop0-vless", 0)
	hop1Tag := storage.GenerateChainNodeCopyTag("tri-mixed", "hop1-trojan", 1)
	hop2Tag := storage.GenerateChainNodeCopyTag("tri-mixed", "hop2-socks", 2)

	hop0, ok := byTag[hop0Tag]
	if !ok || hop0["type"] != "vless" {
		t.Fatalf("hop0 = %#v, ok=%v", hop0, ok)
	}
	if _, hasDetour := hop0["detour"]; hasDetour {
		t.Fatalf("entry hop0 must not set detour: %#v", hop0)
	}

	hop1, ok := byTag[hop1Tag]
	if !ok || hop1["type"] != "trojan" || hop1["detour"] != hop0Tag {
		t.Fatalf("hop1 = %#v, want type=trojan detour=%q", hop1, hop0Tag)
	}

	hop2, ok := byTag[hop2Tag]
	if !ok || hop2["type"] != "socks" || hop2["version"] != "5" || hop2["udp_over_tcp"] != true || hop2["detour"] != hop1Tag {
		t.Fatalf("hop2 = %#v, want type=socks version=5 uot=true detour=%q", hop2, hop1Tag)
	}

	selector, ok := byTag["tri-mixed"]
	if !ok || selector["type"] != "selector" || selector["default"] != hop2Tag {
		t.Fatalf("selector = %#v", selector)
	}
	outs, _ := selector["outbounds"].([]string)
	if len(outs) != 1 || outs[0] != hop2Tag {
		t.Fatalf("selector outbounds = %#v, want [%q]", selector["outbounds"], hop2Tag)
	}

	for _, rawTag := range []string{"hop0-vless", "hop1-trojan", "hop2-socks"} {
		raw, exists := byTag[rawTag]
		if !exists {
			t.Fatalf("raw outbound %q missing", rawTag)
		}
		if _, hasDetour := raw["detour"]; hasDetour {
			t.Fatalf("raw outbound %q must not inherit chain detour: %#v", rawTag, raw)
		}
	}
}
