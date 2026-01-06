package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

func newManager() *Manager {
	return &Manager{
		clients:   make(ClientList),
		usernames: make(ClientName),
	}
}

type Manager struct {
	clients   ClientList
	usernames ClientName
	sync.RWMutex

	messageLog []string
}

func (m *Manager) logMessage(msg string) {
	m.messageLog = append(m.messageLog, msg)
}

func (m *Manager) addClient(c *Client) {
	m.Lock()
	defer m.Unlock()

	m.clients[c] = true
}

func (m *Manager) rmClient(c *Client) {
	m.Lock()
	defer m.Unlock()

	if _, exist := m.clients[c]; exist {

		log.Println("Connection Expired Or Deleted: ", c.usrName)

		c.connection.Close()
		delete(m.clients, c)
		delete(m.usernames, c.usrName)
	}
}

func (m *Manager) serveWS(w http.ResponseWriter, r *http.Request) {

	usrName := r.URL.Query().Get("userName")

	if _, ok := m.usernames[usrName]; ok {
		log.Println("User is trying to register a username that already exist")
		// event handler for same username
	} else {
		log.Println("New Connection Establish:", usrName)
		m.usernames[usrName] = true
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Unable to upgrade connection: ", err)
		return
	}

	client := newClient(conn, m, usrName)
	m.addClient(client)

	go client.readMessage()
	go client.writeMessage()
}
