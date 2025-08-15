package proxy

import (
	"context"
	"encoding/hex"
	"go-ipmi/internal/config"
	"go-ipmi/internal/middlware"
	"net"
	"sync"
	"time"
)

type mapping struct {
	backend *net.UDPConn
	lastRx  time.Time
}

func Run(ctx context.Context, cfg config.Config) error {
	srv, err := net.ListenPacket("udp", cfg.ListenAddr)
	if err != nil {
		return err
	}
	defer srv.Close()

	maps := make(map[string]*mapping)
	var mu sync.Mutex

	// idle clenup
	go func() {
		t := time.NewTicker(15 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				cut := time.Now().Add(-cfg.IdleTTL)
				mu.Lock()
				for k, m := range maps {
					if m.lastRx.Before(cut) {
						m.backend.Close()
						delete(maps, k)
					}
				}
				mu.Unlock()
			}
		}
	}()
	buf := make([]byte, 2048)
	for {
		srv.SetDeadline(time.Now().Add(2 * time.Second))
		n, clientAddr, err := srv.ReadFrom(buf)
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			select {
			case <-ctx.Done():
				return nil
			default:
			}
			continue
		}
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
			}
			return err
		}
		pkt := append([]byte(nil), buf[:n]...)
		key := clientAddr.String()
		mu.Lock()
		m, ok := maps[key]
		if !ok {
			baddr, err := net.ResolveUDPAddr("udp", cfg.BackendAddr)
			if err != nil {
				mu.Unlock()
				continue
			}
			backend, err := net.DialUDP("udp", nil, baddr)
			if err != nil {
				mu.Unlock()
				continue
			}
			m = &mapping{backend: backend, lastRx: time.Now()}
			maps[key] = m

			go func(client net.Addr, m *mapping) {
				bBuf := make([]byte, 2048)
				for {
					nr, _, err := m.backend.ReadFromUDP(bBuf)
					if err != nil {
						return
					}
					resp := append([]byte(nil), bBuf[:nr]...)
					middlware.LogPacket(middlware.LogEntry{
						Dir:    "sc",
						Src:    cfg.BackendAddr,
						Dst:    client.String(),
						Size:   len(resp),
						Tag:    guessTag(resp, false),
						Hex:    hex.EncodeToString(trunc(resp, 256)),
						Sensor: "go_ipmi_proxy",
					})
					_, _ = srv.WriteTo(resp, client)
				}
			}(clientAddr, m)
		}
		m.lastRx = time.Now()
		mu.Unlock()

		// log client -> server
		middlware.LogPacket(middlware.LogEntry{
			Dir:    "cs",
			Src:    clientAddr.String(),
			Dst:    cfg.BackendAddr,
			Size:   len(pkt),
			Tag:    guessTag(pkt, true),
			Hex:    hex.EncodeToString(trunc(pkt, 256)),
			Sensor: "go_ipmi_proxy",
		})
		m.backend.Write(pkt)
	}
}

func trunc(b []byte, n int) []byte {
	if len(b) <= n {
		return b
	}
	return b[:n]
}

func guessTag(pkt []byte, clientToServer bool) string {
	if len(pkt) < 4 {
		return "udp"
	}
	if pkt[0] == 0x06 && pkt[1] == 0x00 { // RMCP version + reserved
		cls := pkt[3]
		switch cls {
		case 0x06: // RMCP+
			if len(pkt) >= 40 && len(pkt) <= 80 {
				if clientToServer {
					return "rmcp+_client_msg"
				}
				return "rmcp+_server_msg"
			}
			return "rmcp+"
		case 0x07:
			return "asf"
		default:
			return "rmcp"
		}
	}
	return "udp"
}
