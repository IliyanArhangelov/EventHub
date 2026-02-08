import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import api from './api';

function MyCreatedEvents() {
    const navigate = useNavigate();
    const [events, setEvents] = useState([]);
    const [loading, setLoading] = useState(true);

    const [attendees, setAttendees] = useState([]);
    const [showAttendeesFor, setShowAttendeesFor] = useState(null);
    const [loadingAttendees, setLoadingAttendees] = useState(false);

    useEffect(() => {
        loadEvents();
    }, []);

    const loadEvents = () => {
        api.get('/organizer/events')
            .then(res => {
                setEvents(res.data || []);
                setLoading(false);
            })
            .catch(err => {
                console.error(err);
                setLoading(false);
            });
    };

    const handleCancelEvent = async (eventId) => {
        if (!window.confirm("Сигурни ли сте, че искате да отмените това събитие?")) return;
        try {
            await api.post(`/events/cancel?id=${eventId}`);
            alert("Събитието е отменено!");
            loadEvents();
        } catch (error) {
            alert("Грешка при отмяна.");
        }
    };

    const handleEdit = (ev) => {
        navigate('/edit', { state: { event: ev } });
    };

    const handleViewAttendees = async (eventId) => {
        if (showAttendeesFor === eventId) {
            setShowAttendeesFor(null);
            return;
        }

        setShowAttendeesFor(eventId);
        setLoadingAttendees(true);
        setAttendees([]);

        try {
            const res = await api.get(`/organizer/attendees?event_id=${eventId}`);
            setAttendees(res.data || []);
        } catch (error) {
            console.error(error);
            alert("Грешка при зареждане на списъка.");
        } finally {
            setLoadingAttendees(false);
        }
    };

    const calculateRevenue = (tickets) => {
        if (!tickets) return 0;
        return tickets.reduce((acc, t) => acc + (t.sold_quantity * t.price), 0);
    };

    const calculateSold = (tickets) => {
        if (!tickets) return 0;
        return tickets.reduce((acc, t) => acc + t.sold_quantity, 0);
    };

    if (loading) return <div style={{padding: 20, color: 'white'}}>Зареждане...</div>;

    return (
        <div style={{ padding: '20px', color: 'white' }}>
            <h1>📊 Моите Събития (Dashboard)</h1>

            {events.length === 0 ? (
                <p>Нямате създадени събития.</p>
            ) : (
                <div style={{display: 'flex', flexDirection: 'column', gap: '20px'}}>
                    {events.map(ev => (
                        <div key={ev.id} style={{
                            background: '#2a2a2a', padding: '20px', borderRadius: '10px',
                            border: ev.status === 'cancelled' ? '1px solid red' : '1px solid #444',
                            opacity: ev.status === 'cancelled' ? 0.7 : 1
                        }}>
                            <div style={{display: 'flex', justifyContent: 'space-between'}}>
                                <div>
                                    <h2 style={{margin: '0 0 10px 0', display: 'flex', alignItems: 'center', gap: 10}}>
                                        {ev.title}
                                        {ev.status === 'cancelled' && <span style={{fontSize: '0.5em', background: 'red', padding: '2px 6px', borderRadius: 4}}>CANCELLED</span>}
                                    </h2>
                                    <p style={{color: '#aaa', margin: 0}}>📍 {ev.location.name}</p>
                                    <p style={{color: '#aaa'}}>📅 {new Date(ev.start_time).toLocaleDateString('bg-BG')}</p>
                                </div>

                                <div style={{textAlign: 'right'}}>
                                    <div style={{marginBottom: '10px'}}>
                                        <span style={{color: '#4caf50', fontWeight: 'bold', fontSize: '1.2em'}}>
                                            {calculateSold(ev.ticket_types)} билета
                                        </span>
                                        <br/>
                                        <span style={{color: '#ffc107', fontWeight: 'bold'}}>
                                            {calculateRevenue(ev.ticket_types).toFixed(2)} лв.
                                        </span>
                                    </div>

                                    <div style={{display: 'flex', gap: '10px', justifyContent: 'flex-end'}}>
                                        <button
                                            onClick={() => handleViewAttendees(ev.id)}
                                            style={{
                                                background: '#17a2b8', color: 'white', border: 'none',
                                                padding: '8px 12px', borderRadius: '5px', cursor: 'pointer'
                                            }}
                                        >
                                            👥 {showAttendeesFor === ev.id ? "Скрий" : "Участници"}
                                        </button>

                                        {ev.status === 'active' && (
                                            <>
                                                <button
                                                    onClick={() => handleEdit(ev)}
                                                    style={{
                                                        background: '#ffc107', color: 'black', border: 'none',
                                                        padding: '8px 12px', borderRadius: '5px', cursor: 'pointer', fontWeight: 'bold'
                                                    }}
                                                >
                                                    ✏️ Редактирай
                                                </button>

                                                <button
                                                    onClick={() => handleCancelEvent(ev.id)}
                                                    style={{
                                                        background: '#dc3545', color: 'white', border: 'none',
                                                        padding: '8px 12px', borderRadius: '5px', cursor: 'pointer'
                                                    }}
                                                >
                                                    🛑 Отмени
                                                </button>
                                            </>
                                        )}
                                    </div>
                                </div>
                            </div>

                            {showAttendeesFor === ev.id && (
                                <div style={{marginTop: '20px', background: '#333', padding: '15px', borderRadius: '8px'}}>
                                    <h4 style={{marginTop: 0, borderBottom: '1px solid #555', paddingBottom: 5}}>Списък с гости:</h4>

                                    {loadingAttendees ? (
                                        <p>Зареждане...</p>
                                    ) : attendees.length === 0 ? (
                                        <p>Все още няма записани участници.</p>
                                    ) : (
                                        <table style={{width: '100%', textAlign: 'left', borderCollapse: 'collapse'}}>
                                            <thead>
                                            <tr style={{color: '#aaa', borderBottom: '1px solid #444'}}>
                                                <th style={{padding: 5}}>Email</th>
                                                <th style={{padding: 5}}>Билет</th>
                                                <th style={{padding: 5}}>Брой</th>
                                                <th style={{padding: 5}}>Сума</th>
                                            </tr>
                                            </thead>
                                            <tbody>
                                            {attendees.map((a, idx) => (
                                                <tr key={idx} style={{borderBottom: '1px solid #444'}}>
                                                    <td style={{padding: 8}}>{a.email}</td>
                                                    <td style={{padding: 8}}>{a.ticket_name}</td>
                                                    <td style={{padding: 8}}>{a.quantity}</td>
                                                    <td style={{padding: 8}}>{a.total_price} лв.</td>
                                                </tr>
                                            ))}
                                            </tbody>
                                        </table>
                                    )}
                                </div>
                            )}
                        </div>
                    ))}
                </div>
            )}
        </div>
    );
}

export default MyCreatedEvents;