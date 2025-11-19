package message

import "github.com/gorilla/websocket"

var Clients = make(map[uint]*websocket.Conn)
