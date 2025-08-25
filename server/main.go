package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"

	"github.com/gliderlabs/ssh"
	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/network"
	peerstore "github.com/libp2p/go-libp2p/core/peer"
	ma "github.com/multiformats/go-multiaddr"
	gossh "golang.org/x/crypto/ssh"
)

const ProtocolID = "/ssh/1.0.0"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: client <server-multiaddr>    e.g. /ip4/1.2.3.4/tcp/4001/p2p/<peerID>")
		return
	}
	serverAddr := os.Args[1]

	ctx := context.Background()
	h, err := libp2p.New()
	if err != nil {
		log.Fatal(err)
	}
	defer h.Close()

	// parse multiaddr to AddrInfo
	maddr, err := ma.NewMultiaddr(serverAddr)
	if err != nil {
		log.Fatal(err)
	}
	ai, err := peerstore.AddrInfoFromP2pAddr(maddr)
	if err != nil {
		log.Fatal(err)
	}

	// connect to the server peer (establish underlying connection)
	if err := h.Connect(ctx, *ai); err != nil {
		log.Fatalf("failed to connect to server: %v", err)
	}
	log.Printf("connected to %s\n", ai.ID)

	server := ssh.Server{
		Addr:            ":2221",
		PasswordHandler: func(ctx ssh.Context, password string) bool { return true },
		ChannelHandlers: map[string]ssh.ChannelHandler{
			"session": func(srv *ssh.Server, conn *gossh.ServerConn, newChan gossh.NewChannel, ctx ssh.Context) {
				client, _, err := newChan.Accept()
				fmt.Println("new ssh channel")
				if err != nil {
					log.Printf("could not accept channel: %v", err)
					return
				}

				var peerID peerstore.ID = ai.ID

				// Agent
				s, err := h.NewStream(ctx, peerID, ProtocolID)
				if err != nil {
					log.Printf("failed to open stream: %v", err)
					return
				}

				defer s.Close()

				c, _, _, err := gossh.NewClientConn(NewStreamConn(s), "", &gossh.ClientConfig{
					Auth: []gossh.AuthMethod{
						gossh.Password(""), // no password auth
					},
					HostKeyCallback: gossh.InsecureIgnoreHostKey(),
				})
				if err != nil {
					log.Printf("could not create client conn: %v", err)
					return
				}

				agent, _, err := c.OpenChannel("session", nil)
				if err != nil {
					log.Printf("could not open channel: %v", err)
					return
				}

				agent.SendRequest("shell", true, nil)

				defer io.ReadWriteCloser(agent).Close()

				log.Printf("accepted local conn")

				go func() {
					_, err = io.Copy(agent, client)
				}()

				_, err = io.Copy(client, agent)

				log.Printf("closed conn")

				client.Close()
			},
		},
	}

	server.ListenAndServe()
}

type StreamConn struct {
	stream network.Stream
}

func NewStreamConn(s network.Stream) net.Conn { return &StreamConn{stream: s} }

func (c *StreamConn) Read(b []byte) (int, error) {
	return c.stream.Read(b)
}

func (c *StreamConn) Write(b []byte) (int, error) {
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
