package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"nova/backend/config"
	"nova/backend/party"
	"nova/backend/protocol"
)

func TestWifiInviteAndShutdown(t *testing.T) {
	oldStore := store
	oldLimiter := createLimiter
	defer func() { store = oldStore; createLimiter = oldLimiter }()
	store = party.NewPartyStore()
	createLimiter = newIPRateLimiter(time.Minute, config.CreateRatePerMinute, config.RateLimitMaxEntries)
	room, err := startWifi(net.IPv4(127, 0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	stopped := false
	defer func() {
		if !stopped {
			room.stop()
		}
	}()
	roots := x509.NewCertPool()
	roots.AddCert(room.leaf)
	cfg := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: cfg}, Timeout: 5 * time.Second}
	register := func(path, user string) (string, string) {
		body := "{\"userId\":\"" + user + "\",\"deviceId\":\"" + user + "\",\"displayName\":\"" + user + "\"}"
		res, err := client.Post(room.base+path, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var reply struct{ Code, Token string }
		if json.NewDecoder(res.Body).Decode(&reply) != nil || reply.Token == "" {
			t.Fatal(res.Status)
		}
		return reply.Code, reply.Token
	}
	code, _ := register("/api/parties", "host")
	web := "http://127.0.0.1:" + strings.Split(room.base, "/")[4]
	res, err := client.Get(web + "/invite/" + code)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(page), "nova://party/"+code+"?server="+url.QueryEscape(room.base)) {
		t.Fatal("bad invite")
	}
	_, token := register("/api/parties/"+code+"/join", "guest")
	dial := websocket.Dialer{TLSClientConfig: cfg}
	conn, _, err := dial.Dial("wss"+strings.TrimPrefix(room.base, "https")+"/ws/parties/"+code, http.Header{"Authorization": []string{"Bearer " + token}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var frame map[string]any
	if err = conn.ReadJSON(&frame); err != nil {
		t.Fatal(err)
	}
	room.stop()
	stopped = true
	for frame["type"] != protocol.FrameBye {
		if err = conn.ReadJSON(&frame); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = client.Get(web + "/invite/" + code); err == nil {
		t.Fatal("landing still reachable")
	}
}
func TestWifiRejectsNonLocalHosts(t *testing.T) {
	if _, err := startWifi(net.IPv4(203, 0, 113, 1)); err == nil {
		t.Fatal("accepted public address")
	}
}
