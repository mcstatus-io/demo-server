package java

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"main/src/config"
	"main/src/util"
)

const connectionTimeout = time.Second * 10

var (
	socket  net.Listener   = nil
	conf    *config.Config = nil
	favicon string         = ""
)

func init() {
	if stat, err := os.Stat("server-icon.png"); err == nil && !stat.IsDir() {
		data, err := os.ReadFile("server-icon.png")

		if err != nil {
			log.Fatal(err)
		}

		favicon = "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	}
}

// Listen creates a new TCP socket server using the address specified in the configuration file.
func Listen(c *config.Config) (err error) {
	conf = c

	socket, err = net.Listen("tcp", fmt.Sprintf("%s:%d", c.JavaEdition.Status.Host, c.JavaEdition.Status.Port))

	return
}

// Close closes the socket server.
func Close() error {
	return socket.Close()
}

// AcceptConnections should be started in a Goroutine and accepts new connections from the socket server.
func AcceptConnections() {
	for {
		conn, err := socket.Accept()

		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}

			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(connectionTimeout)); err != nil {
		return
	}

	nextState, err := readHandshakePacket(conn)

	if err != nil {
		return
	}

	switch nextState {
	case nextStateStatus:
		{
			var payload int64

			if err = readRequestPacket(conn); err != nil {
				return
			}

			if err = writeResponsePacket(conn); err != nil {
				return
			}

			if payload, err = readPingPacket(conn); err != nil {
				return
			}

			if err = writePongPacket(conn, payload); err != nil {
				return
			}

			return
		}
	case nextStateLogin:
		{
			uuid, err := readLoginStartPacket(conn)

			if err != nil {
				return
			}

			if err = writeDisconnectPacket(conn, conf.JavaEdition.Status.DisconnectReason); err != nil {
				return
			}

			if uuid != nil && conf.JavaEdition.Status.AddLoginsToSamplePlayers {
				go util.AddSamplePlayer(*uuid, conf.JavaEdition.Status.AddLoginsToSamplePlayersLimit)
			}

			return
		}
	}
}
