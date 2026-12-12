package dns

import (
	"fmt"
	"log"
	"net"
	"time"

	"github.com/miekg/dns"

	"github.com/izr-labs/izr-gate/internal/filtering"
	"github.com/izr-labs/izr-gate/internal/logs"
)

type Server struct {
	Address  string
	Upstream string
	Filter   *filtering.Engine
	Logger   *logs.Logger
}

func New(address, upstream string, filter *filtering.Engine, logger *logs.Logger) *Server {
	return &Server{
		Address:  address,
		Upstream: upstream,
		Filter:   filter,
		Logger:   logger,
	}
}

func (s *Server) Start() error {
	udpConn, err := net.ListenPacket("udp", s.Address)
	if err != nil {
		return fmt.Errorf("DNS UDP listen: %w", err)
	}

	tcpListener, err := net.Listen("tcp", s.Address)
	if err != nil {
		_ = udpConn.Close()
		return fmt.Errorf("DNS TCP listen: %w", err)
	}

	udpServer := &dns.Server{
		PacketConn: udpConn,
		Handler:    dns.HandlerFunc(s.handle),
	}

	tcpServer := &dns.Server{
		Listener: tcpListener,
		Handler:  dns.HandlerFunc(s.handle),
	}

	errCh := make(chan error, 2)

	go func() {
		errCh <- udpServer.ActivateAndServe()
	}()

	go func() {
		errCh <- tcpServer.ActivateAndServe()
	}()

	log.Printf("DNS UDP/TCP listening on %s", s.Address)

	err = <-errCh

	_ = udpServer.Shutdown()
	_ = tcpServer.Shutdown()

	return err
}

func (s *Server) handle(w dns.ResponseWriter, r *dns.Msg) {
	if len(r.Question) == 0 {
		return
	}

	question := r.Question[0]
	domain := question.Name

	clientHost, _, _ := net.SplitHostPort(w.RemoteAddr().String())

	if s.Filter != nil && s.Filter.IsBlocked(domain) {
		response := new(dns.Msg)
		response.SetReply(r)
		response.Rcode = dns.RcodeNameError

		_ = w.WriteMsg(response)
		s.record(domain, "blocked", clientHost)
		return
	}

	client := &dns.Client{
		Net:     "udp",
		Timeout: 4 * time.Second,
	}

	response, _, err := client.Exchange(r, s.Upstream)
	if err != nil {
		failure := new(dns.Msg)
		failure.SetReply(r)
		failure.Rcode = dns.RcodeServerFailure
		_ = w.WriteMsg(failure)
		return
	}

	_ = w.WriteMsg(response)
	s.record(domain, "allowed", clientHost)
}

func (s *Server) record(domain, action, client string) {
	if s.Logger == nil {
		return
	}

	if err := s.Logger.Record(logs.Entry{
		Domain: domain,
		Action: action,
		Client: client,
	}); err != nil {
		log.Printf("DNS log error: %v", err)
	}
}
