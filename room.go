package main

import "net"

type room struct {
	name    string               // name of the room
	members map[net.Addr]*client // map of clients in the room, pointer

}

func (r *room) broadcast(sender *client, msg string) {
	for addr, m := range r.members {
		if addr != sender.conn.RemoteAddr() {
			m.msg(msg)
		}
	}
}
