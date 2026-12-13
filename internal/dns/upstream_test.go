
package dns

import (
	"net"
	"strconv"
	"testing"
	"time"

	mdns "github.com/miekg/dns"
)

func TestExchangeUpstreamRetriesTCPWhenUDPTruncated(t *testing.T) {
	udpConn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen UDP: %v", err)
	}

	udpAddress := udpConn.LocalAddr().(*net.UDPAddr)

	tcpAddress := net.JoinHostPort(
		udpAddress.IP.String(),
		strconv.Itoa(udpAddress.Port),
	)

	tcpListener, err := net.Listen("tcp", tcpAddress)
	if err != nil {
		_ = udpConn.Close()
		t.Fatalf("listen TCP: %v", err)
	}

	udpServer := &mdns.Server{
		PacketConn: udpConn,
		Handler: mdns.HandlerFunc(func(
			writer mdns.ResponseWriter,
			request *mdns.Msg,
		) {
			response := new(mdns.Msg)
			response.SetReply(request)
			response.Truncated = true

			if err := writer.WriteMsg(response); err != nil {
				t.Errorf("write truncated UDP response: %v", err)
			}
		}),
	}

	tcpServer := &mdns.Server{
		Listener: tcpListener,
		Handler: mdns.HandlerFunc(func(
			writer mdns.ResponseWriter,
			request *mdns.Msg,
		) {
			response := new(mdns.Msg)
			response.SetReply(request)

			response.Answer = append(response.Answer, &mdns.A{
				Hdr: mdns.RR_Header{
					Name:   mdns.Fqdn("example.com"),
					Rrtype: mdns.TypeA,
					Class:  mdns.ClassINET,
					Ttl:    60,
				},
				A: net.ParseIP("192.0.2.1").To4(),
			})

			if err := writer.WriteMsg(response); err != nil {
				t.Errorf("write TCP response: %v", err)
			}
		}),
	}

	udpDone := make(chan error, 1)
	tcpDone := make(chan error, 1)

	go func() {
		udpDone <- udpServer.ActivateAndServe()
	}()

	go func() {
		tcpDone <- tcpServer.ActivateAndServe()
	}()

	t.Cleanup(func() {
		_ = udpServer.Shutdown()
		_ = tcpServer.Shutdown()

		select {
		case <-udpDone:
		case <-time.After(2 * time.Second):
		}

		select {
		case <-tcpDone:
		case <-time.After(2 * time.Second):
		}
	})

	request := new(mdns.Msg)
	request.SetQuestion(mdns.Fqdn("example.com"), mdns.TypeA)

	server := &Server{
		Upstream: tcpAddress,
	}

	response, err := server.exchangeUpstream(request)
	if err != nil {
		t.Fatalf("exchangeUpstream returned an error: %v", err)
	}

	if response == nil {
		t.Fatal("expected a DNS response")
	}

	if response.Truncated {
		t.Fatal("expected the TCP retry to return a complete response")
	}

	if len(response.Answer) != 1 {
		t.Fatalf("expected one DNS answer, got %d", len(response.Answer))
	}

	answer, ok := response.Answer[0].(*mdns.A)
	if !ok {
		t.Fatalf("expected an A record, got %T", response.Answer[0])
	}

	if !answer.A.Equal(net.ParseIP("192.0.2.1")) {
		t.Fatalf("unexpected A record address: %s", answer.A)
	}
}
