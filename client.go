package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

type client struct {
	conn     net.Conn     //connection to the server
	nick     string       //username of the user, default is anonymous
	room     *room        //current room user is in
	commands chan command //channel for commands to be processed
}

func (c *client) readInput() {
	intro := `Welcome to the Chatroom! Availabile commands:
	- /username: Create or change your username
	- /join: Create or Join a new room
	- /rooms: List all created rooms
	- /msg: Message others in the room
	- /quit: Exits the session
	`

	intro = strings.ReplaceAll(intro, "\n", "\r\n")
	c.conn.Write([]byte(intro))

	reader := bufio.NewReader(c.conn)

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		msg = strings.Trim(msg, "\r\n")

		args := strings.Split(msg, " ")
		cmd := strings.TrimSpace(args[0])

		switch cmd {
		case "/username":
			c.commands <- command{
				id:     CMD_USERNAME,
				client: c,
				args:   args,
			}
		case "/join":
			c.commands <- command{
				id:     CMD_JOIN,
				client: c,
				args:   args,
			}
		case "/rooms":
			c.commands <- command{
				id:     CMD_ROOMS,
				client: c,
				args:   args,
			}
		case "/msg":
			c.commands <- command{
				id:     CMD_MSG,
				client: c,
				args:   args,
			}
		case "/quit":
			c.commands <- command{
				id:     CMD_QUIT,
				client: c,
				args:   args,
			}
		default:
			c.err(fmt.Errorf("unknown command: %s", cmd))

		}
	}

}

func (c *client) err(err error) {
	c.conn.Write([]byte("Err: " + err.Error() + "\r\n"))
}
func (c *client) msg(msg string) {
	c.conn.Write([]byte(">: " + msg + "\r\n"))
}
