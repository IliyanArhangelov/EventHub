const API_URL = "http://localhost:8080";
let token = localStorage.getItem("token"); // Проверяваме дали има запазен токен

// При зареждане на страницата
document.addEventListener("DOMContentLoaded", () => {
    if (token) {
        showApp();
    }
});

// --- AUTH FUNCTIONS ---

async function login() {
    const email = document.getElementById("login-email").value;
    const password = document.getElementById("login-password").value;

    const response = await fetch(`${API_URL}/login`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password })
    });

    if (response.ok) {
        const data = await response.json();
        token = data.token;
        localStorage.setItem("token", token); // Запазваме токена в браузъра
        showApp();
    } else {
        alert("Login failed!");
    }
}

async function register() {
    const email = document.getElementById("reg-email").value;
    const password = document.getElementById("reg-password").value;
    const role = document.getElementById("reg-role").value;

    const response = await fetch(`${API_URL}/register`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password, role })
    });

    if (response.ok) {
        alert("Registered! Now please login.");
    } else {
        alert("Registration failed.");
    }
}

function logout() {
    token = null;
    localStorage.removeItem("token");
    document.getElementById("auth-section").classList.remove("hidden");
    document.getElementById("app-section").classList.add("hidden");
}

function showApp() {
    document.getElementById("auth-section").classList.add("hidden");
    document.getElementById("app-section").classList.remove("hidden");

    // Декодиране на токена, за да видим ролята (проста проверка)
    const payload = JSON.parse(atob(token.split('.')[1]));
    if (payload.role === 'organizer') {
        document.getElementById("create-event-box").classList.remove("hidden");
    }

    loadEvents();
    loadMyBookings();
}

// --- EVENT FUNCTIONS ---

async function loadEvents() {
    const response = await fetch(`${API_URL}/events`);
    const events = await response.json();

    const container = document.getElementById("events-list");
    container.innerHTML = "";

    if (!events) return;

    events.forEach(ev => {
        const div = document.createElement("div");
        div.className = "card";
        div.innerHTML = `
            <h3>${ev.title}</h3>
            <p>${ev.description}</p>
            <p><b>Start:</b> ${ev.start_time}</p>
            <button class="btn" onclick="bookEvent(${ev.id})">Book Ticket (VIP)</button>
        `;
        container.appendChild(div);
    });
}

async function createEvent() {
    const title = document.getElementById("ev-title").value;
    const desc = document.getElementById("ev-desc").value;

    // За простота пращаме твърди дати и локация, както в curl примера
    const response = await fetch(`${API_URL}/events`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": `Bearer ${token}`
        },
        body: JSON.stringify({
            title: title,
            description: desc,
            start_time: "2024-12-01T10:00:00Z",
            end_time: "2024-12-01T12:00:00Z",
            location: { name: "Web Created", address: "Internet", capacity: 100, coordinates: "0,0" },
            ticket_types: [{ name: "VIP", price: 50, quantity: 100 }]
        })
    });

    if (response.ok) {
        alert("Event created!");
        loadEvents();
    } else {
        alert("Failed to create event");
    }
}

// --- BOOKING FUNCTIONS ---

async function bookEvent(eventId) {
    // В реална ситуация тук ще избираме тип билет. Сега хардкодваме ID=1 или 2
    // За теста предполагаме, че ticket_type_id се взима динамично.
    // Тъй като UI е прост, ще пробваме с ID=1 (първия създаден билет в базата)

    const response = await fetch(`${API_URL}/bookings`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": `Bearer ${token}`
        },
        body: JSON.stringify({
            event_id: eventId,
            ticket_type_id: 1, // ВНИМАНИЕ: Това зависи от базата ти!
            quantity: 1
        })
    });

    if (response.ok) {
        alert("Booking successful!");
        loadMyBookings();
    } else {
        const err = await response.text();
        alert("Booking failed: " + err);
    }
}

async function loadMyBookings() {
    const response = await fetch(`${API_URL}/my-bookings`, {
        headers: { "Authorization": `Bearer ${token}` }
    });

    if (!response.ok) return;

    const bookings = await response.json();
    const container = document.getElementById("bookings-list");
    container.innerHTML = "";

    if (!bookings) return;

    bookings.forEach(b => {
        const div = document.createElement("div");
        div.className = "card";
        div.innerHTML = `Event: <b>${b.event_title}</b> | Status: ${b.status} | Price: ${b.total_price}`;
        container.appendChild(div);
    });
}