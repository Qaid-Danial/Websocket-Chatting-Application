package main

import (
	"log"

	"github.com/gorilla/websocket"
)

type ClientList map[*Client]bool
type ClientName map[string]bool

type Client struct {
	connection *websocket.Conn
	manager    *Manager

	egress chan []byte

	usrName string
}

func newClient(conn *websocket.Conn, man *Manager, name string) *Client {
	return &Client{
		connection: conn,
		manager:    man,

		egress: make(chan []byte),

		usrName: name,
	}
}

func (c *Client) writeMessage() {
	defer func() {
		c.manager.rmClient(c)
	}()

	for {
		select {
		case message, ok := <-c.egress:
			if !ok {
				if err := c.connection.WriteMessage(websocket.CloseMessage, nil); err != nil {
					log.Println("Connection closed: ", err)
				}
				return
			}

			if err := c.connection.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Println("Failed to send Message: ", err)
			}
			// log.Println("message sent")
		}
	}
}

func (c *Client) readMessage() {
	defer func() {
		c.manager.rmClient(c)
	}()

	for {
		_, payload, err := c.connection.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Println("Unexpected Error: ", err)
			}
			break
		}

		newMessage := c.usrName + ": " + string(payload)

		for wsclient := range c.manager.clients {
			wsclient.egress <- []byte(newMessage)
		}

		log.Println("Message Received from", newMessage)
		c.manager.logMessage(string(payload))

		// c.egress <- payload
	}
}
