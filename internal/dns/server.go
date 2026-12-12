
package dns

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	mdns "github.com/miekg/dns"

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
		return fmt.Errorf("DNS UDP listener: %w", err)
	}

	tcpListener, err := net.Listen("tcp", s.Address)
	if err != nil {
		udpConn.Close()
		return fmt.Errorf("DNS TCP listener: %w", err)
	}

	udpServer := &mdns.Server{
		PacketConn: udpConn,
		Handler:    mdns.HandlerFunc(s.handle),
	}

	tcpServer := &mdns.Server{
		Listener: tcpListener,
		Handler:  mdns.HandlerFunc(s.handle),
	}

	errorsChannel := make(chan error, 2)

	go func() {
		errorsChannel <- udpServer.ActivateAndServe()
	}()

	go func() {
		errorsChannel <- tcpServer.ActivateAndServe()
	}()

	log.Printf("DNS UDP/TCP listening on %s", s.Address)

	err = <-errorsChannel

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_ = udpServer.ShutdownContext(ctx)
	_ = tcpServer.ShutdownContext(ctx)

	return err
}

func (s *Server) handle(w mdns.ResponseWriter, r *mdns.Msg) {
	if len(r.Question) == 0 {
		return
	}

	question := r.Question[0]
	domain := question.Name

	clientHost, _, _ := net.SplitHostPort(w.RemoteAddr().String())

	if s.Filter != nil && s.Filter.IsBlocked(domain) {
		response := new(mdns.Msg)
		response.SetReply(r)
		response.Rcode = mdns.RcodeNameError

		_ = w.WriteMsg(response)
		s.record(domain, "blocked", clientHost)
		return
	}

	client := &mdns.Client{
		Net:     "udp",
		Timeout: 4 * time.Second,
	}

	response, _, err := client.Exchange(r, s.Upstream)
	if err != nil {
		failure := new(mdns.Msg)
		failure.SetReply(r)
		failure.Rcode = mdns.RcodeServerFailure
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
		log.Printf("DNS logging error: %v", err)
	}
}
