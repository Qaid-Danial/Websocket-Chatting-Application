const chatBox = document.getElementById("chat");
const messages = document.getElementById("message");

// Get the query parameters
const urlParams = new URLSearchParams(window.location.search);
const userName = urlParams.get("userName"); // "danial" or whatever was passed

console.log(userName)

const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
socket = new WebSocket(`${protocol}//${window.location.host}/chat/ws?userName=${userName}`);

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
