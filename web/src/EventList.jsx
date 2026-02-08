import { useEffect, useState } from 'react';
import api from './api';
import BookingModal from './BookingModal'; // <--- 1. Импортираме модала

function EventList() {
    const [events, setEvents] = useState([]);

    // 2. State за избраното събитие (ако е null, модалът е скрит)
    const [selectedEvent, setSelectedEvent] = useState(null);

    useEffect(() => {
        // Тук имаше проблем с null, затова слагаме || []
        api.get('/events')
            .then(res => setEvents(res.data || []))
            .catch(err => console.error(err));
    }, []);

    // Помощна функция за билети (събира общия брой за дисплей)
    const getTotalTickets = (tickets) => {
        if (!tickets) return 0;
        return tickets.reduce((acc, t) => acc + (t.quantity - t.sold_quantity), 0);
    };

    return (
        <div style={{ padding: 20 }}>
            <h1>Предстоящи Събития</h1>

            {/* 3. Ако има избрано събитие, показваме Модала */}
            {selectedEvent && (
                <BookingModal
                    event={selectedEvent}
                    onClose={() => setSelectedEvent(null)}
                />
            )}

            <div style={{ display: 'flex', flexWrap: 'wrap', gap: '20px' }}>
                {events.map(ev => (
                    <div key={ev.id} style={{
                        border: '1px solid #ddd', borderRadius: '8px', width: '300px', overflow: 'hidden', boxShadow: '0 2px 5px rgba(0,0,0,0.1)'
                    }}>
                        {/* Снимка */}
                        <div style={{ height: '200px', backgroundColor: '#eee' }}>
                            {ev.image_url ? (
                                <img src={ev.image_url} alt={ev.title} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                            ) : (
                                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%' }}>Без снимка</div>
                            )}
                        </div>

                        {/* Инфо */}
                        <div style={{ padding: '15px' }}>
                            <h3>{ev.title}</h3>
                            <p style={{ color: '#666' }}>{ev.description}</p>
                            <p>📍 {ev.location.name}</p>
                            <p>🎫 Свободни места: {getTotalTickets(ev.ticket_types)}</p>

                            {/* 4. Бутонът вече отваря модала */}
                            <button
                                onClick={() => setSelectedEvent(ev)}
                                style={{
                                    width: '100%', padding: '10px', background: '#28a745', color: 'white',
                                    border: 'none', cursor: 'pointer', marginTop: '10px'
                                }}
                            >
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