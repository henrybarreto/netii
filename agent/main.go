package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"github.com/gliderlabs/ssh"
	libp2p "github.com/libp2p/go-libp2p"
	network "github.com/libp2p/go-libp2p/core/network"
)

const ProtocolID = "/ssh/1.0.0"

func main() {
	h, err := libp2p.New()
	if err != nil {
		log.Fatal(err)
	}
	defer h.Close()

	// Create a SOCKS5 server instance with default config
	// socksConf := &socks5.Config{}
	// socksServer, err := socks5.New(socksConf)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	var server *ssh.Server = &ssh.Server{
		Addr: ":2222",
		ConnCallback: func(ctx ssh.Context, conn net.Conn) net.Conn {
			fmt.Println(ctx)
			fmt.Println(conn)

			return conn
		},
		PasswordHandler: func(ctx ssh.Context, password string) bool {
			return true
		},
		Handler: func(s ssh.Session) {
			fmt.Printf("new SSH session from %s\n", s.RemoteAddr())

			io.WriteString(s, "This is a placeholder for SOCKS5 handling.\n")

			time.Sleep(2 * time.Second)

			io.WriteString(s, "Goodbye!\n")

			s.Exit(0)

			s.Close()
		},
	}

	go server.ListenAndServe()

	// Set stream handler: wrap stream as net.Conn and serve SOCKS5 on it
	h.SetStreamHandler(ProtocolID, func(s network.Stream) {
		// log.Printf("incoming stream from %s\n", s.Conn().RemotePeer())

		// conn := NewStreamConn(s)
		// // Serve SOCKS5 protocol on this connection
		// if err := socksServer.ServeConn(conn); err != nil {
		// 	log.Printf("socks serve error: %v\n", err)
		// }
		// _ = s.Close()

		log.Printf("incoming SSH connection from %s\n", s.Conn().RemotePeer())

		server.HandleConn(NewStreamConn(s))

		log.Printf("SSH session from %s closed\n", s.Conn().RemotePeer())
	})

	// Print listening addresses
	fmt.Println("server id:", h.ID())
	for _, a := range h.Addrs() {
		fmt.Printf(" - %s/p2p/%s\n", a.String(), h.ID())
	}

	// keep running
	select {}
}

// StreamConn wraps a libp2p stream to implement net.Conn minimally.
type StreamConn struct {
	stream network.Stream
}

func NewStreamConn(s network.Stream) net.Conn { return &StreamConn{stream: s} }

func (c *StreamConn) Read(b []byte) (int, error) {
	log.Printf("StreamConn Read: requesting %d bytes\n", len(b))

	return c.stream.Read(b)
}

func (c *StreamConn) Write(b []byte) (int, error) {
	log.Printf("StreamConn Write: sending %d bytes\n", len(b))

	return c.stream.Write(b)
}
func (c *StreamConn) Close() error { return c.stream.Close() }

func (c *StreamConn) LocalAddr() net.Addr  { return dummyAddr("libp2p-local") }
func (c *StreamConn) RemoteAddr() net.Addr { return dummyAddr("libp2p-remote") }

func (c *StreamConn) SetDeadline(t time.Time) error      { return nil }
func (c *StreamConn) SetReadDeadline(t time.Time) error  { return nil }
func (c *StreamConn) SetWriteDeadline(t time.Time) error { return nil }

// dummyAddr is a tiny net.Addr implementation for compatibility.
type dummyAddr string

func (d dummyAddr) Network() string { return string(d) }
func (d dummyAddr) String() string  { return string(d) }
