import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import api from './api';

function CreateEvent() {
    const navigate = useNavigate();

    // --- STATE ---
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

    // Билети
    const [tickets, setTickets] = useState([
        { name: 'Standard', price: 0, quantity: 100 }
    ]);

    const handleTicketChange = (index, field, value) => {
        const newTickets = [...tickets];
        newTickets[index][field] = value;
        setTickets(newTickets);
    };

    const addTicketType = () => {
        setTickets([...tickets, { name: '', price: 0, quantity: 0 }]);
    };

    const removeTicketType = (index) => {
        const newTickets = tickets.filter((_, i) => i !== index);
        setTickets(newTickets);
    };

    // --- SUBMIT ---
    const handleSubmit = async (e) => {
        e.preventDefault();

        // 1. Качване на снимка (ако има)
        let imageUrl = "";
        if (file) {
            setUploading(true);
            const formData = new FormData();
            formData.append('file', file);

            try {
                const res = await api.post('/upload', formData, {
                    headers: { 'Content-Type': 'multipart/form-data' }
                });
                imageUrl = res.data.url;
            } catch (err) {
                console.error("Upload failed", err);
                alert("Грешка при качване на снимката");
                setUploading(false);
                return;
            }
        }

        // 2. Създаване на събитието
        const eventData = {
            title,
            description,
            image_url: imageUrl,
            start_time: new Date(start).toISOString(),
            end_time: new Date(end).toISOString(),
            location: {
                name: locName,
                address: locAddress,
                capacity: parseInt(locCapacity),
                coordinates: ""
            },
            ticket_types: tickets.map(t => ({
                name: t.name,
                price: parseFloat(t.price),
                quantity: parseInt(t.quantity)
            }))
        };

        try {
            await api.post('/events', eventData);
            alert("Събитието е създадено успешно!");
            navigate('/events');
        } catch (error) {
            console.error(error);
            alert("Грешка при създаване на събитието.");
        } finally {
            setUploading(false);
        }
    };

    // --- STYLES ---
    const containerStyle = {
        maxWidth: '700px',
        margin: '40px auto',
        padding: '30px',
        backgroundColor: '#2a2a2a', // Тъмен фон на картата
        borderRadius: '10px',
        boxShadow: '0 4px 15px rgba(0,0,0,0.5)',
        color: '#ffffff'
    };

    const sectionTitleStyle = {
        borderBottom: '1px solid #444',
        paddingBottom: '10px',
        marginBottom: '20px',
        marginTop: '30px',
        color: '#4caf50'
    };

    const labelStyle = {
        display: 'block',
        marginBottom: '8px',
        fontWeight: 'bold',
        color: '#ccc',
        fontSize: '0.9rem'
    };

    const inputStyle = {
        width: '100%',
        padding: '12px',
        marginBottom: '15px',
        backgroundColor: '#333', // Тъмно поле
        border: '1px solid #555',
        borderRadius: '6px',
        color: 'white', // Бял текст
        fontSize: '1rem',
        boxSizing: 'border-box' // За да не излизат от рамката
    };

    return (
        <div style={containerStyle}>
            <h1 style={{textAlign: 'center', marginTop: 0}}>Create New Event</h1>

            <form onSubmit={handleSubmit}>

                {/* --- MAIN INFO --- */}
                <h3 style={sectionTitleStyle}>📝 Основна информация</h3>

                <label style={labelStyle}>Заглавие</label>
                <input style={inputStyle} type="text" value={title} onChange={e => setTitle(e.target.value)} required placeholder="Напр. Рок Концерт 2024" />

                <label style={labelStyle}>Описание</label>
                <textarea
                    style={{...inputStyle, height: '100px', resize: 'vertical'}}
                    value={description} onChange={e => setDescription(e.target.value)}
                    required placeholder="Опиши какво ще се случи..."
                />

                <div style={{display: 'flex', gap: '20px'}}>
                    <div style={{flex: 1}}>
                        <label style={labelStyle}>Начало</label>
                        <input style={inputStyle} type="datetime-local" value={start} onChange={e => setStart(e.target.value)} required />
                    </div>
                    <div style={{flex: 1}}>
                        <label style={labelStyle}>Край</label>
                        <input style={inputStyle} type="datetime-local" value={end} onChange={e => setEnd(e.target.value)} required />
                    </div>
                </div>

                <label style={labelStyle}>Снимка (Банер)</label>
                <input style={inputStyle} type="file" onChange={e => setFile(e.target.files[0])} />

                {/* --- LOCATION --- */}
                <h3 style={sectionTitleStyle}>📍 Локация</h3>

                <label style={labelStyle}>Име на мястото</label>
                <input style={inputStyle} type="text" value={locName} onChange={e => setLocName(e.target.value)} required placeholder="Напр. Зала Арена София" />

                <label style={labelStyle}>Адрес</label>
                <input style={inputStyle} type="text" value={locAddress} onChange={e => setLocAddress(e.target.value)} required placeholder="ул. Примерна 123" />

                <label style={labelStyle}>Капацитет</label>
                <input style={inputStyle} type="number" value={locCapacity} onChange={e => setLocCapacity(e.target.value)} required />

                {/* --- TICKETS --- */}
                <h3 style={sectionTitleStyle}>🎟️ Билети</h3>

                {tickets.map((t, index) => (
                    <div key={index} style={{
                        background: '#3a3a3a',
                        padding: '15px',
                        borderRadius: '8px',
                        marginBottom: '15px',
                        border: '1px solid #555'
                    }}>
                        <div style={{display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '10px'}}>
                            <span style={{fontWeight: 'bold', color: '#ffc107'}}>Билет #{index + 1}</span>
                            {tickets.length > 1 && (
                                <button type="button" onClick={() => removeTicketType(index)} style={{background: 'red', color: 'white', border: 'none', padding: '5px 10px', borderRadius: '4px', cursor: 'pointer'}}>
                                    🗑️ Изтрий
                                </button>
                            )}
                        </div>

                        <div style={{display: 'flex', gap: '10px'}}>
                            <div style={{flex: 2}}>
                                <label style={{...labelStyle, fontSize: '0.8rem'}}>Име (напр. VIP)</label>
                                <input
                                    type="text"
                                    value={t.name}
                                    onChange={e => handleTicketChange(index, 'name', e.target.value)}
                                    style={{...inputStyle, marginBottom: 0}}
                                    placeholder="Standard"
                                />
                            </div>
                            <div style={{flex: 1}}>
                                <label style={{...labelStyle, fontSize: '0.8rem'}}>Цена (лв)</label>
                                <input
                                    type="number"
                                    value={t.price}
                                    onChange={e => handleTicketChange(index, 'price', e.target.value)}
                                    style={{...inputStyle, marginBottom: 0}}
                                />
                            </div>
                            <div style={{flex: 1}}>
                                <label style={{...labelStyle, fontSize: '0.8rem'}}>Бройка</label>
                                <input
                                    type="number"
                                    value={t.quantity}
                                    onChange={e => handleTicketChange(index, 'quantity', e.target.value)}
                                    style={{...inputStyle, marginBottom: 0}}
                                />
                            </div>
                        </div>
                    </div>
                ))}

                <button
                    type="button"
                    onClick={addTicketType}
                    style={{ padding: '10px 15px', background: '#3498db', color: 'white', border: 'none', cursor: 'pointer', borderRadius: '4px', width: '100%', marginBottom: '20px' }}
                >
                    + Добави друг вид билет
                </button>

                {/* --- SUBMIT BUTTON --- */}
                <button
                    type="submit"
                    disabled={uploading}
                    style={{
                        width: '100%',
                        padding: '15px',
                        backgroundColor: uploading ? '#555' : '#28a745',
                        color: 'white',
                        fontSize: '18px',
                        fontWeight: 'bold',
                        border: 'none',
                        borderRadius: '8px',
                        cursor: uploading ? 'not-allowed' : 'pointer',
                        marginTop: '10px',
                        transition: 'background 0.3s'
                    }}
                >
                    {uploading ? "⏳ КАЧВАНЕ..." : "🚀 ПУБЛИКУВАЙ СЪБИТИЕТО"}
                </button>

            </form>
        </div>
    );
}

export default CreateEvent;