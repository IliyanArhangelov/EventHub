import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
// import api from './api'; // Може да го махнеш, ако не го ползваш тук директно

function CreateEvent() {
    const navigate = useNavigate();

    // --- 1. STATE (Променливите, където се пазят данните) ---
    const [title, setTitle] = useState('');
    const [description, setDescription] = useState('');
    const [start, setStart] = useState('');
    const [end, setEnd] = useState('');

    // Локация
    const [locName, setLocName] = useState('');
    const [locAddress, setLocAddress] = useState('');
    const [locCapacity, setLocCapacity] = useState(100);

    // Снимка
    const [file, setFile] = useState(null);
    const [uploading, setUploading] = useState(false);

    // Билети (Масив от обекти)
    const [tickets, setTickets] = useState([
        { name: 'Standard', price: 0, quantity: 100 }
    ]);

    // Функция за промяна на конкретен билет от списъка
    const handleTicketChange = (index, field, value) => {
        const newTickets = [...tickets];
        newTickets[index][field] = value;
        setTickets(newTickets);
    };

    // Функция за добавяне на нов ред за билет
    const addTicketType = () => {
        setTickets([...tickets, { name: '', price: 0, quantity: 0 }]);
    };

    // --- 2. ИЗПРАЩАНЕ КЪМ СЪРВЪРА ---
    const handleSubmit = async (e) => {
        e.preventDefault();
        const token = localStorage.getItem("token");

        if (!token) {
            alert("Моля, влезте в профила си!");
            return;
        }

        // ВАЖНО: Тук събираме данните, използвайки ВЕРНИТЕ имена от State-а горе
        const eventData = {
            title: title,
            description: description,
            image_url: "https://images.unsplash.com/photo-1492684223066-81342ee5ff30", // Временно

            location: {
                name: locName,        // Ползваме locName!
                address: locAddress,  // Ползваме locAddress!
                capacity: parseInt(locCapacity) // Ползваме locCapacity!
            },

            start_time: new Date(start).toISOString(), // Ползваме start!
            end_time: new Date(end).toISOString(),     // Ползваме end!

            // Тук взимаме масива tickets и го форматираме правилно за Go
            ticket_types: tickets.map(t => ({
                name: t.name,
                price: parseFloat(t.price),
                quantity: parseInt(t.quantity)
            }))
        };

        try {
            console.log("📤 Изпращам данни:", eventData); // За дебъгване

            const response = await fetch("http://localhost:8080/events", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "Authorization": `Bearer ${token}`
                },
                body: JSON.stringify(eventData)
            });

            if (response.ok) {
                alert("✅ УСПЕХ! Събитието е създадено.");
                navigate('/'); // Връща те на началната страница
            } else {
                const err = await response.text();
                console.error("Грешка от сървъра:", err);
                alert("Грешка: " + err);
            }
        } catch (error) {
            console.error("Network Error:", error);
            alert("Сървърна грешка! Провери дали Go сървърът работи.");
        }
    };

    // --- 3. СТИЛОВЕ ---
    const sectionStyle = {
        border: '1px solid #ccc',
        padding: '20px',
        borderRadius: '8px',
        backgroundColor: '#f9f9f9',
        marginBottom: '20px'
    };

    const labelStyle = {
        display: 'block',
        fontWeight: 'bold',
        marginBottom: '5px',
        color: '#333'
    };

    const inputStyle = {
        width: '100%',
        padding: '10px',
        marginBottom: '15px',
        borderRadius: '4px',
        border: '1px solid #ddd',
        boxSizing: 'border-box'
    };

    return (
        <div style={{ padding: '40px', maxWidth: '800px', margin: '0 auto', fontFamily: 'Arial, sans-serif' }}>
            <h1 style={{ textAlign: 'center', color: '#2c3e50' }}>Създай Ново Събитие</h1>

            <form onSubmit={handleSubmit}>

                {/* СЕКЦИЯ 1: ОСНОВНА ИНФОРМАЦИЯ */}
                <div style={sectionStyle}>
                    <h3 style={{ marginTop: 0 }}>📝 Основна Информация</h3>

                    <label style={labelStyle}>Заглавие на събитието:</label>
                    <input
                        type="text"
                        placeholder="Напр. Годишен концерт 2024"
                        value={title}
                        onChange={e => setTitle(e.target.value)}
                        required
                        style={inputStyle}
                    />

                    <label style={labelStyle}>Описание:</label>
                    <textarea
                        rows="4"
                        placeholder="Опиши събитието тук..."
                        value={description}
                        onChange={e => setDescription(e.target.value)}
                        style={inputStyle}
                    />
                </div>

                {/* СЕКЦИЯ 2: ВРЕМЕ */}
                <div style={sectionStyle}>
                    <h3 style={{ marginTop: 0 }}>⏰ Време на провеждане</h3>

                    <div style={{ display: 'flex', gap: '20px' }}>
                        <div style={{ flex: 1 }}>
                            <label style={labelStyle}>Начало:</label>
                            <input
                                type="datetime-local"
                                value={start}
                                onChange={e => setStart(e.target.value)}
                                required
                                style={inputStyle}
                            />
                        </div>
                        <div style={{ flex: 1 }}>
                            <label style={labelStyle}>Край:</label>
                            <input
                                type="datetime-local"
                                value={end}
                                onChange={e => setEnd(e.target.value)}
                                required
                                style={inputStyle}
                            />
                        </div>
                    </div>
                </div>

                {/* СЕКЦИЯ 3: ЛОКАЦИЯ */}
                <div style={sectionStyle}>
                    <h3 style={{ marginTop: 0 }}>📍 Място / Локация</h3>

                    <label style={labelStyle}>Име на мястото:</label>
                    <input
                        type="text"
                        placeholder="Напр. Зала Арена София"
                        value={locName}
                        onChange={e => setLocName(e.target.value)}
                        required
                        style={inputStyle}
                    />

                    <label style={labelStyle}>Точен Адрес:</label>
                    <input
                        type="text"
                        placeholder="Напр. бул. България 1"
                        value={locAddress}
                        onChange={e => setLocAddress(e.target.value)}
                        required
                        style={inputStyle}
                    />

                    <label style={labelStyle}>Капацитет:</label>
                    <input
                        type="number"
                        placeholder="1000"
                        value={locCapacity}
                        onChange={e => setLocCapacity(e.target.value)}
                        style={inputStyle}
                    />
                </div>

                {/* СЕКЦИЯ 4: БИЛЕТИ */}
                <div style={sectionStyle}>
                    <h3 style={{ marginTop: 0 }}>🎫 Видове Билети и Цени</h3>

                    {tickets.map((t, index) => (
                        <div key={index} style={{
                            display: 'flex', gap: '10px', alignItems: 'flex-end',
                            padding: '10px', background: '#fff', border: '1px solid #ddd', marginBottom: '10px'
                        }}>
                            <div style={{ flex: 2 }}>
                                <label style={{ fontSize: '12px', fontWeight: 'bold' }}>Име</label>
                                <input
                                    type="text"
                                    placeholder="Напр. VIP"
                                    value={t.name}
                                    onChange={e => handleTicketChange(index, 'name', e.target.value)}
                                    style={{ ...inputStyle, marginBottom: 0 }}
                                />
                            </div>

                            <div style={{ flex: 1 }}>
                                <label style={{ fontSize: '12px', fontWeight: 'bold' }}>Цена</label>
                                <input
                                    type="number"
                                    placeholder="0.00"
                                    value={t.price}
                                    onChange={e => handleTicketChange(index, 'price', e.target.value)}
                                    style={{ ...inputStyle, marginBottom: 0 }}
                                />
                            </div>

                            <div style={{ flex: 1 }}>
                                <label style={{ fontSize: '12px', fontWeight: 'bold' }}>Брой</label>
                                <input
                                    type="number"
                                    placeholder="Брой"
                                    value={t.quantity}
                                    onChange={e => handleTicketChange(index, 'quantity', e.target.value)}
                                    style={{ ...inputStyle, marginBottom: 0 }}
                                />
                            </div>
                        </div>
                    ))}

                    <button
                        type="button"
                        onClick={addTicketType}
                        style={{ padding: '8px 15px', background: '#3498db', color: 'white', border: 'none', cursor: 'pointer', borderRadius: '4px' }}
                    >
                        + Добави билет
                    </button>
                </div>

                <button
                    type="submit"
                    disabled={uploading}
                    style={{
                        width: '100%',
                        padding: '15px',
                        backgroundColor: uploading ? '#95a5a6' : '#27ae60',
                        color: 'white',
                        fontSize: '18px',
                        fontWeight: 'bold',
                        border: 'none',
                        borderRadius: '5px',
                        cursor: uploading ? 'not-allowed' : 'pointer'
                    }}
                >
                    {uploading ? "КАЧВАНЕ..." : "🚀 ПУБЛИКУВАЙ СЪБИТИЕТО"}
                </button>
            </form>
        </div>
    );
}

export default CreateEvent;