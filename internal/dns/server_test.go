package dns

import (
	"fmt"
	"net"
	"testing"
	"time"

	mdns "github.com/miekg/dns"

	"github.com/izr-labs/izr-gate/internal/filtering"
	"github.com/izr-labs/izr-gate/internal/rules"
)

func TestDNSServerUDPAndTCP(t *testing.T) {
	upstreamPacket, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	upstream := &mdns.Server{
		PacketConn: upstreamPacket,
		Handler: mdns.HandlerFunc(func(w mdns.ResponseWriter, r *mdns.Msg) {
			response := new(mdns.Msg)
			response.SetReply(r)

			for _, question := range r.Question {
				if question.Qtype == mdns.TypeA {
					record, err := mdns.NewRR(
						fmt.Sprintf(
							"%s 60 IN A 192.0.2.10",
							question.Name,
						),
					)
					if err == nil {
						response.Answer = append(response.Answer, record)
					}
				}
			}

			_ = w.WriteMsg(response)
		}),
	}

	go func() {
		_ = upstream.ActivateAndServe()
	}()

	defer upstream.Shutdown()

	manager := rules.New(
		t.TempDir() + "/rules.json",
	)

	if err := manager.Load(); err != nil {
		t.Fatal(err)
	}

	if err := manager.Add("blocked.example", "block"); err != nil {
		t.Fatal(err)
	}

	filter := filtering.New(manager)

	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	address := probe.Addr().String()
	_ = probe.Close()

	server := New(
		address,
		upstreamPacket.LocalAddr().String(),
		filter,
		nil,
	)

	if err := server.Start(); err != nil {
		t.Fatal(err)
	}

	defer server.Shutdown()

	tests := []struct {
		name     string
		network  string
		domain   string
		wantCode int
	}{
		{
			name:     "UDP allowed domain",
			network:  "udp",
			domain:   "allowed.example",
			wantCode: mdns.RcodeSuccess,
		},
		{
			name:     "TCP allowed domain",
			network:  "tcp",
			domain:   "allowed.example",
			wantCode: mdns.RcodeSuccess,
		},
		{
			name:     "UDP blocked domain",
			network:  "udp",
			domain:   "blocked.example",
			wantCode: mdns.RcodeNameError,
		},
		{
			name:     "TCP blocked domain",
			network:  "tcp",
			domain:   "blocked.example",
			wantCode: mdns.RcodeNameError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := new(mdns.Msg)
			request.SetQuestion(
				mdns.Fqdn(test.domain),
				mdns.TypeA,
			)

			client := &mdns.Client{
				Net:     test.network,
				Timeout: 3 * time.Second,
			}

			response, _, err := client.Exchange(request, address)
			if err != nil {
				t.Fatalf("DNS request failed: %v", err)
			}

			if response.Rcode != test.wantCode {
				t.Fatalf(
					"expected DNS response code %d, got %d",
					test.wantCode,
					response.Rcode,
				)
			}

			if test.wantCode == mdns.RcodeSuccess &&
				len(response.Answer) == 0 {
				t.Fatal("expected an upstream DNS answer")
			}
		})
	}
}
