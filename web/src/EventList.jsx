import { useEffect, useState } from 'react';
import api from './api';

function EventList() {
    // 1. Инициализираме стейта с празен масив [], а не null
    const [events, setEvents] = useState([]);

    useEffect(() => {
        api.get('/events')
            .then(res => {
                console.log("Events loaded:", res.data);
                // 2. ТУК Е ПОПРАВКАТА:
                // Ако res.data е null (няма събития), слагаме []
                setEvents(res.data || []);
            })
            .catch(err => console.error("Error loading events:", err));
    }, []);

    return (
        <div style={{ padding: 20 }}>
            <h1>Предстоящи Събития</h1>

            {/* Показваме съобщение, ако списъкът е празен */}
            {events.length === 0 && <p>В момента няма активни събития.</p>}

            <div style={{ display: 'flex', flexWrap: 'wrap', gap: '20px' }}>
                {events.map(ev => (
                    <div key={ev.id} style={{
                        border: '1px solid #ddd',
                        borderRadius: '8px',
                        width: '300px',
                        overflow: 'hidden',
                        boxShadow: '0 2px 5px rgba(0,0,0,0.1)'
                    }}>
                        {/* СНИМКА */}
                        <div style={{ height: '200px', backgroundColor: '#eee' }}>
                            {ev.image_url ? (
                                <img
                                    src={ev.image_url}
                                    alt={ev.title}
                                    style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                                />
                            ) : (
                                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%', color: '#666' }}>
                                    Без снимка
                                </div>
                            )}
                        </div>

                        {/* ИНФОРМАЦИЯ */}
                        <div style={{ padding: '15px' }}>
                            <h3 style={{ margin: '0 0 10px 0' }}>{ev.title}</h3>
                            <p style={{ color: '#666', fontSize: '14px' }}>{ev.description}</p>
                            <p><strong>📍 Локация:</strong> {ev.location.name}</p>
                            <p><strong>📅 Дата:</strong> {new Date(ev.start_time).toLocaleDateString()}</p>

                            <button style={{
                                width: '100%',
                                padding: '10px',
                                background: '#28a745',
                                color: 'white',
                                border: 'none',
                                cursor: 'pointer',
                                marginTop: '10px',
                                borderRadius: '4px'
                            }}>
                                Купи Билет
                            </button>
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
}

export default EventList;