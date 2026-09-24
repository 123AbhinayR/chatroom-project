# Chatroom Project

A simple TCP chatroom server written in Go. Clients connect over a raw socket, join rooms, and message each other in real time.

## Running the server

```
go run .
```

The server listens on port 9090.

## Connecting

Windows:
```
telnet localhost 9090
```
(You may need to enable the Telnet Client under "Turn Windows features on or off".)

Mac/Linux:
```
nc localhost 9090
```

## Commands

| Command | Description |
|---|---|
| `/username <name>` | Set or change your username |
| `/join <room>` | Create or join a room |
| `/rooms` | List all active rooms |
| `/msg <message>` | Send a message to your current room |
| `/quit` | Disconnect |

## How it works

Each client connection runs on its own goroutine and reads commands from the socket. Commands are sent over a channel to a central server, which manages rooms and broadcasts messages to everyone in the same room.
