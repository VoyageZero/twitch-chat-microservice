package models

import (
	"github.com/gorilla/websocket"
	"time"
)

type Client struct {
	// ws connection
	conn        *websocket.Conn
	ChatUser    User
	Channel     string
	messageChan chan Message
	errorChan   chan error
	done        chan struct{}
}

type User struct {
	UserId    string
	Username  string
	UserLogin string
	Color     string
}

type Broadcaster struct {
	Channel string
}

type Message struct {
	Channel       Broadcaster
	Username      string
	UsernameColor string
	Body          string
	Timestamp     time.Time
}
