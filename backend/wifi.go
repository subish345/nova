package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"nova/backend/protocol"
	"sync"
	"time"
)

// The embedded host binds only the Wi-Fi address selected by Android. Only
// the invite landing page is served over HTTP. Room data always uses TLS.
type wifiRoom struct {
	api, landing *http.Server
	base         string
	mu           sync.Mutex
	sockets      map[net.Conn]bool
	closed       bool
	done         chan struct{}
	leaf         *x509.Certificate
}

func (room *wifiRoom) stop() {
	close(room.done)
	// Let connected guests leave immediately instead of reconnecting forever.
	var sent sync.WaitGroup
	for _, code := range hubInst.ActiveCodes() {
		for _, id := range hubInst.MembersOnline(code) {
			sent.Go(func() { hubInst.Send(code, id, map[string]any{"type": protocol.FrameBye, "reason": "ended"}) })
		}
	}
	sent.Wait()
	room.mu.Lock()
	room.closed = true
	for c := range room.sockets {
		c.Close()
	}
	room.mu.Unlock()
	room.api.Close()
	room.landing.Close()
	for _, p := range store.All() {
		hubInst.DropParty(p.Code)
		store.Drop(p.Code)
	}
}
func (room *wifiRoom) track(c net.Conn, state http.ConnState) {
	room.mu.Lock()
	defer room.mu.Unlock()
	if state == http.StateNew {
		if room.closed {
			c.Close()
			return
		}
		room.sockets[c] = true
	} else if state == http.StateClosed || state == http.StateHijacked {
		delete(room.sockets, c)
	}
}
func startWifi(ip net.IP) (*wifiRoom, error) {
	if ip.To4() == nil || !(ip.IsPrivate() || ip.IsLoopback()) {
		return nil, errors.New("expected a private IPv4 address")
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(now.UnixNano()), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(48 * time.Hour),
		IPAddresses: []net.IP{ip}, KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	host := ip.String()
	addr := host + ":0"
	api, err := net.Listen("tcp4", addr)
	if err != nil {
		return nil, err
	}
	web, err := net.Listen("tcp4", addr)
	if err != nil {
		api.Close()
		return nil, err
	}
	prefix := fmt.Sprintf("/nova-wifi/%d/%x", web.Addr().(*net.TCPAddr).Port, sha256.Sum256(der))
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		api.Close()
		web.Close()
		return nil, err
	}
	room := &wifiRoom{leaf: leaf, done: make(chan struct{}), base: "https://" + api.Addr().String() + prefix, sockets: make(map[net.Conn]bool)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("POST /api/parties", func(w http.ResponseWriter, r *http.Request) {
		remote, _, _ := net.SplitHostPort(r.RemoteAddr)
		if remote != host || len(store.All()) > 0 {
			http.Error(w, "Host only", 403)
			return
		}
		handleCreateParty(w, r)
	})
	mux.HandleFunc("POST /api/parties/{code}/join", handleJoinParty)
	mux.HandleFunc("GET /api/parties/{code}/preview", handlePreviewParty)
	mux.HandleFunc("POST /api/parties/{code}/leave", handleLeaveParty)
	mux.HandleFunc("GET /ws/parties/{code}", handleWebSocket)
	page := http.NewServeMux()
	page.HandleFunc("GET /invite/{code}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		serveInvite(w, r, room.base)
	})
	room.api = &http.Server{
		Handler: http.StripPrefix(prefix, mux), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, ConnState: room.track,
	}
	room.landing = &http.Server{Handler: page, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 10 * time.Second}
	listener := tls.NewListener(api, &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}})
	go room.api.Serve(listener)
	go room.landing.Serve(web)
	return room, nil
}
