# How this program operates

This program is a WebSocket-based chat server written in Go. Here's a breakdown of its operation:

## 1. Server Setup (`main.go`)

*   The `main` function starts an HTTP server on port 8080.
*   It uses `setupRoutes` to configure two main handlers:
    *   `http.Handle("/", ...)`: This serves static files (like `index.html` and `script.js`) from the `./frontend` directory. This is the user-facing part of the application.
    *   `http.HandleFunc("/ws", ...)`: This sets up a WebSocket endpoint at `/ws`. All WebSocket connections are handled by the `serveWS` method on a `Manager` instance.

## 2. Connection Management (`manager.go`)

*   The `Manager` is the central hub of the server. It keeps track of all connected clients in a `map` called `clients`.
*   To prevent race conditions when multiple clients connect or disconnect at the same time, it uses a `sync.RWMutex` to safely lock the `clients` map before modifying it.
*   When a new user navigates to the frontend and their browser attempts to open a WebSocket connection to `/ws`, the `serveWS` function is triggered.
*   `serveWS` "upgrades" the standard HTTP connection to a WebSocket connection, creates a new `Client` object for this connection, and adds it to the `Manager`'s list of clients.
*   Crucially, for each new client, it launches two concurrent background processes (goroutines): `client.readMessage()` and `client.writeMessage()`.

## 3. Client Handling (`client.go`)

*   Each `Client` object represents a single user connected via WebSocket. It contains a pointer to the connection itself and a channel called `egress` which acts as a queue for outgoing messages.
*   **`readMessage()`**: This function runs in a continuous loop, waiting to receive messages from its specific client. When a message comes in:
    1.  It logs the message to the server console.
    2.  It then loops through *every client* connected to the manager and sends the received message to each client's `egress` channel. This effectively broadcasts the message to everyone.
*   **`writeMessage()`**: This function also runs in a continuous loop, but it waits for messages to appear on the client's `egress` (outgoing) channel. When it receives a message from this channel, it writes it over the WebSocket to the client's browser.

**In summary:**

The application functions as a chat room. When a client sends a message to the server, the server doesn't just process it; it immediately broadcasts that message to every other connected client, including the original sender. The `Manager` keeps track of who is connected, and each `Client` is responsible for reading its own incoming messages and writing its own outgoing ones.