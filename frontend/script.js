const chatBox = document.getElementById("chat");
const messages = document.getElementById("message");

window.onload = function () {

    do {
        usrName = prompt("Please Input Unser Name: ")
    } while (usrName === null || usrName === "")

    if (window["WebSocket"]) {
        console.log("Websocket Available")

        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
        socket = new WebSocket(`${protocol}//${window.location.host}/ws?usrName=${encodeURIComponent(usrName)}`);

        socket.onmessage = function (event) {

            // console.log(event)
            // console.log(event.data)

            // const messageLog = JSON.parse(event.data)

            if (event.data !== null) {
                // chatBox.innerHTML = "";
                // event.data.forEach(msg => 
                const messageElement = document.createElement("p");
                messageElement.textContent = event.data;
                chatBox.appendChild(messageElement);
                // });
                chatBox.scrollTop = chatBox.scrollHeight;
            }
        }
    } else {
        console.log("Websocket Unavailable")
    }
}

messages.addEventListener('keydown', (event) => {
    if (event.key === 'Enter') {
        sendMessage();
    }
})

function sendMessage() {

    if (messages != null) {
        console.log(messages.value);
        socket.send(messages.value);

        messages.value = "";
    }
    return false;
}
