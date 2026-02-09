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

        setLoadingAttendees(true);
        setShowAttendeesFor(eventId);

        try {
            const res = await api.get(`/bookings/attendees?event_id=${eventId}`);
            setAttendees(res.data || []);
        } catch (error) {
            console.error(error);
            alert("Грешка при зареждане на присъстващите.");
        } finally {
            setLoadingAttendees(false);
        }
    };

    if (loading) return <div style={{color: 'white', padding: 20, textAlign: 'center'}}>Зареждане...</div>;

    return (
        <div style={{ padding: '20px', color: 'white' }}>
            <h1>📅 Моите Събития (Dashboard)</h1>

            {events.length === 0 ? (
                <div style={{ textAlign: 'center', padding: '40px', background: '#2a2a2a', borderRadius: '10px' }}>
                    <p>Нямате създадени събития.</p>
                    <button
                        onClick={() => navigate('/create')}
                        style={{ padding: '10px 20px', background: '#ffeb3b', color: 'black', border: 'none', borderRadius: '5px', fontWeight: 'bold', cursor: 'pointer' }}
                    >
                        + Създай Първото
                    </button>
                </div>
            ) : (
                <div style={{ display: 'grid', gap: '20px' }}>
                    {events.map(ev => (
                        <div key={ev.id} style={{ background: '#2a2a2a', padding: '20px', borderRadius: '12px', boxShadow: '0 4px 15px rgba(0,0,0,0.3)', borderLeft: ev.status === 'cancelled' ? '5px solid #ff4d4d' : '5px solid #4caf50' }}>
                            <div style={{ display: 'flex', gap: '20px', alignItems: 'start' }}>
                                <img
                                    src={ev.image_url || 'https://via.placeholder.com/150'}
                                    alt={ev.title}
                                    style={{ width: '150px', height: '100px', objectFit: 'cover', borderRadius: '8px' }}
                                />
                                <div style={{ flex: 1 }}>
                                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                                        <h2 style={{ marginTop: 0 }}>{ev.title}</h2>
                                        <span style={{
                                            background: ev.status === 'active' ? '#4caf50' : '#ff4d4d',
                                            padding: '5px 10px', borderRadius: '5px', fontSize: '0.8em', fontWeight: 'bold'
                                        }}>
                                            {ev.status.toUpperCase()}
                                        </span>
                                    </div>
                                    <p style={{ color: '#aaa', margin: '5px 0' }}>
                                        📍 {ev.location.name}, {ev.location.address}
                                    </p>
                                    <p style={{ color: '#aaa', margin: '5px 0' }}>
                                        🕒 {new Date(ev.start_time).toLocaleString()}
                                    </p>

                                    <div style={{ marginTop: '15px', display: 'flex', gap: '10px' }}>
                                        <button
                                            onClick={() => handleEdit(ev)}
                                            disabled={ev.status === 'cancelled'}
                                            style={{ padding: '8px 15px', background: '#3498db', color: 'white', border: 'none', borderRadius: '5px', cursor: ev.status === 'cancelled' ? 'not-allowed' : 'pointer', opacity: ev.status === 'cancelled' ? 0.5 : 1 }}
                                        >
                                            ✏️ Редакция
                                        </button>
                                        <button
                                            onClick={() => handleViewAttendees(ev.id)}
                                            style={{ padding: '8px 15px', background: '#9c27b0', color: 'white', border: 'none', borderRadius: '5px', cursor: 'pointer' }}
                                        >
                                            👥 Виж участници
                                        </button>
                                        {ev.status === 'active' && (
                                            <button
                                                onClick={() => handleCancelEvent(ev.id)}
                                                style={{ padding: '8px 15px', background: '#dc3545', color: 'white', border: 'none', borderRadius: '5px', cursor: 'pointer' }}
                                            >
                                                ❌ Отмени
                                            </button>
                                        )}
                                    </div>
                                </div>
                            </div>

                            {showAttendeesFor === ev.id && (
                                <div style={{ marginTop: '20px', background: '#333', padding: '15px', borderRadius: '8px', animation: 'fadeIn 0.3s' }}>
                                    <h3 style={{ borderBottom: '1px solid #555', paddingBottom: '10px', marginTop: 0 }}>📋 Списък с присъстващи</h3>

                                    {loadingAttendees ? (
                                        <p>Зареждане...</p>
                                    ) : attendees.length === 0 ? (
                                        <p>Няма записани участници.</p>
                                    ) : (
                                        <table style={{width: '100%', borderCollapse: 'collapse'}}>
                                            <thead>
                                            <tr style={{background: '#444', textAlign: 'left'}}>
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
                                                    <td style={{padding: 8}}>{a.total_price.toFixed(2)} лв.</td>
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