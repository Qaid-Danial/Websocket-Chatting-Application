document.addEventListener("DOMContentLoaded", () => {
    const loginForm = document.querySelector("form");
    const usernameInput = document.getElementById("username");

    loginForm.addEventListener("submit", (event) => {
        event.preventDefault();
        const username = usernameInput.value.trim();
        if (username) {
            // We will pass the username to the chat page via a query parameter.
            window.location.href = `/chat/?userName=${username}`;
        }
    });
});
