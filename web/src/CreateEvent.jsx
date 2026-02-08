import { useState } from 'react';
import api from './api';
import { useNavigate } from 'react-router-dom';

function CreateEvent() {
    const navigate = useNavigate();

    // State
    const [title, setTitle] = useState('');
    const [description, setDescription] = useState('');
    const [start, setStart] = useState('');
    const [end, setEnd] = useState('');

    const [locName, setLocName] = useState('');
    const [locAddress, setLocAddress] = useState('');
    const [locCapacity, setLocCapacity] = useState(100);

    const [file, setFile] = useState(null);
    const [uploading, setUploading] = useState(false);

    const [tickets, setTickets] = useState([
        { name: 'Standard', price: 0, quantity: 100 }
    ]);

    // Helpers
    const handleTicketChange = (index, field, value) => {
        const newTickets = [...tickets];
        newTickets[index][field] = value;
        setTickets(newTickets);
    };

    const addTicketType = () => {
        setTickets([...tickets, { name: 'New Ticket', price: 0, quantity: 0 }]);
    };

    // --- ТУК Е ВАЖНАТА ЧАСТ ---
    const handleSubmit = async (e) => {
        e.preventDefault();
        console.log("🟢 1. Бутонът е натиснат!");

        // Проверка за токен
        const token = localStorage.getItem('token');
        if (!token) {
            alert("ГРЕШКА: Не си логнат!");
            return;
        }

        try {
            setUploading(true);
            let imageUrl = "";

            // Стъпка 1: Качване на снимка
            if (file) {
                console.log("🔵 2. Започва качване на снимка...", file.name);
                const formData = new FormData();
                formData.append('file', file);

                const uploadRes = await api.post('/upload', formData, {
                    headers: { 'Content-Type': 'multipart/form-data' }
                });
                console.log("✅ 3. Снимката е качена:", uploadRes.data);
                imageUrl = uploadRes.data.url;
            } else {
                console.log("⚪ 2. Няма избрана снимка, пропускаме.");
            }

            // Стъпка 2: Подготовка на данните
            console.log("🔵 4. Подготовка на JSON данните...");

            // Валидация на числата
            const formattedTickets = tickets.map(t => ({
                name: t.name,
                price: parseFloat(t.price) || 0,     // Защита срещу NaN
                quantity: parseInt(t.quantity) || 0  // Защита срещу NaN
            }));

            const eventData = {
                title,
                description,
                image_url: imageUrl,
                start_time: new Date(start).toISOString(),
                end_time: new Date(end).toISOString(),
                location: {
                    name: locName,
                    address: locAddress,
                    capacity: parseInt(locCapacity) || 0,
                    coordinates: "0,0"
                },
                ticket_types: formattedTickets
            };

            console.log("📦 5. Изпращаме към backend:", eventData);

            // Стъпка 3: Създаване на събитието
            const res = await api.post('/events', eventData);
            console.log("✅ 6. УСПЕХ! Отговор от сървъра:", res.data);

            alert("Събитието е създадено успешно!");
            navigate('/events');

        } catch (error) {
            console.error("🔴 ГРЕШКА:", error);
            setUploading(false);

            if (error.response) {
                // Сървърът е върнал грешка (напр. 400, 401, 403, 500)
                console.log("Data:", error.response.data);
                console.log("Status:", error.response.status);

                if (error.response.status === 403) {
                    alert("ГРЕШКА 403: Нямаш права! Трябва да си ORGANIZER, а не USER.");
                } else if (error.response.status === 400) {
                    alert("ГРЕШКА 400: Невалидни данни. Виж конзолата.");
                } else {
                    alert(`Грешка от сървъра: ${error.response.status}`);
                }
            } else if (error.request) {
                // Няма връзка със сървъра
                alert("Грешка: Сървърът не отговаря (Network Error).");
            } else {
                // JavaScript грешка
                alert("JavaScript Грешка: " + error.message);
            }
        } finally {
            setUploading(false);
        }
    };

    return (
        <div style={{ padding: 20, maxWidth: 600, margin: '0 auto', fontFamily: 'Arial' }}>
            <h2>Създай Ново Събитие</h2>
            <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '15px' }}>

                <input type="text" placeholder="Заглавие" value={title} onChange={e => setTitle(e.target.value)} required style={{padding: 8}} />
                <textarea placeholder="Описание" value={description} onChange={e => setDescription(e.target.value)} style={{padding: 8}} />

                <div style={{border: '1px solid #ddd', padding: 10}}>
                    <label>Снимка: </label>
                    <input type="file" onChange={e => setFile(e.target.files[0])} />
                </div>

                <div style={{display: 'flex', gap: 10}}>
                    <label>Начало: <input type="datetime-local" value={start} onChange={e => setStart(e.target.value)} required /></label>
                    <label>Край: <input type="datetime-local" value={end} onChange={e => setEnd(e.target.value)} required /></label>
                </div>

                <h3>Локация</h3>
                <input type="text" placeholder="Име на мястото" value={locName} onChange={e => setLocName(e.target.value)} required style={{padding: 8}} />
                <input type="text" placeholder="Адрес" value={locAddress} onChange={e => setLocAddress(e.target.value)} required style={{padding: 8}} />
                <input type="number" placeholder="Капацитет" value={locCapacity} onChange={e => setLocCapacity(e.target.value)} style={{padding: 8}} />

                <h3>Билети</h3>
                {tickets.map((t, index) => (
                    <div key={index} style={{display: 'flex', gap: 5}}>
                        <input type="text" placeholder="Тип" value={t.name} onChange={e => handleTicketChange(index, 'name', e.target.value)} />
                        <input type="number" placeholder="Цена" value={t.price} onChange={e => handleTicketChange(index, 'price', e.target.value)} />
                        <input type="number" placeholder="Брой" value={t.quantity} onChange={e => handleTicketChange(index, 'quantity', e.target.value)} />
                    </div>
                ))}
                <button type="button" onClick={addTicketType}>+ Още билети</button>

                <button type="submit" disabled={uploading} style={{
                    marginTop: 20, padding: 15, background: uploading ? 'gray' : 'green', color: 'white', fontSize: 18, cursor: 'pointer'
                }}>
                    {uploading ? "КАЧВАНЕ..." : "СЪЗДАЙ СЪБИТИЕ"}
                </button>
            </form>
        </div>
    );
}

export default CreateEvent;