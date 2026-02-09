import { useEffect, useState } from 'react';
import api from './api';

function AdminPanel() {
    const [users, setUsers] = useState([]);
    const [events, setEvents] = useState([]);
    const [bookings, setBookings] = useState([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        const fetchData = async () => {
            try {
                const [usersRes, eventsRes, bookingsRes] = await Promise.all([
                    api.get('/admin/users'),
                    api.get('/events'),
                    api.get('/admin/bookings')
                ]);
                setUsers(Array.isArray(usersRes.data) ? usersRes.data : []);
                setEvents(Array.isArray(eventsRes.data) ? eventsRes.data : []);
                setBookings(Array.isArray(bookingsRes.data) ? bookingsRes.data : []);
            } catch (err) {
                console.error(err);
            } finally {
                setLoading(false);
            }
        };
        fetchData();
    }, []);

    const deleteUser = async (id) => {
        if (!window.confirm("Изтриване на потребител?")) return;
        try {
            await api.delete(`/admin/users?id=${id}`);
            setUsers(prev => prev.filter(u => u.id !== id));
        } catch (err) {
            alert("Грешка при изтриване");
        }
    };

    const cancelEvent = async (id) => {
        if (!window.confirm("Отмяна на събитието?")) return;
        try {
            await api.post(`/events/cancel?id=${id}`);
            const res = await api.get('/events');
            setEvents(Array.isArray(res.data) ? res.data : []);
        } catch (err) {
            alert("Грешка при модерация");
        }
    };

    if (loading) return <div style={{ color: 'white', padding: 20, textAlign: 'center' }}>Зареждане...</div>;

    return (
        <div style={{ padding: '20px', color: 'white' }}>
            <h1 style={{ textAlign: 'center', marginBottom: '40px' }}>🛡️ Административен контрол</h1>

            <section style={{ marginBottom: '50px' }}>
                <h2 style={{ borderBottom: '1px solid #444', paddingBottom: '10px' }}>🎫 Всички Резервации</h2>
                <div style={{ overflowX: 'auto' }}>
                    <table style={{ width: '100%', borderCollapse: 'collapse', background: '#2a2a2a', borderRadius: '8px' }}>
                        <thead style={{ background: '#333' }}>
                        <tr>
                            <th style={{ padding: '15px', textAlign: 'left' }}>Потребител</th>
                            <th style={{ padding: '15px', textAlign: 'left' }}>Събитие</th>
                            <th style={{ padding: '15px', textAlign: 'left' }}>Билет</th>
                            <th style={{ padding: '15px', textAlign: 'left' }}>Количество</th>
                            <th style={{ padding: '15px', textAlign: 'left' }}>Сума</th>
                        </tr>
                        </thead>
                        <tbody>
                        {bookings.map(b => (
                            <tr key={b.id} style={{ borderBottom: '1px solid #444' }}>
                                <td style={{ padding: '15px' }}>{b.user_email || b.user_id}</td>
                                <td style={{ padding: '15px' }}>{b.event_title}</td>
                                <td style={{ padding: '15px' }}>{b.ticket_type_name}</td>
                                <td style={{ padding: '15px' }}>{b.quantity}</td>
                                <td style={{ padding: '15px' }}>{b.total_price.toFixed(2)} лв.</td>
                            </tr>
                        ))}
                        </tbody>
                    </table>
                </div>
            </section>

            <section style={{ marginBottom: '50px' }}>
                <h2 style={{ borderBottom: '1px solid #444', paddingBottom: '10px' }}>👤 Потребители</h2>
                <div style={{ overflowX: 'auto' }}>
                    <table style={{ width: '100%', borderCollapse: 'collapse', background: '#2a2a2a', borderRadius: '8px' }}>
                        <thead style={{ background: '#333' }}>
                        <tr>
                            <th style={{ padding: '15px', textAlign: 'left' }}>Имейл</th>
                            <th style={{ padding: '15px', textAlign: 'left' }}>Роля</th>
                            <th style={{ padding: '15px', textAlign: 'center' }}>Действие</th>
                        </tr>
                        </thead>
                        <tbody>
                        {users.map(u => (
                            <tr key={u.id} style={{ borderBottom: '1px solid #444' }}>
                                <td style={{ padding: '15px' }}>{u.email}</td>
                                <td style={{ padding: '15px' }}>
                                    <span style={{ padding: '4px 8px', borderRadius: '4px', fontSize: '0.8em', background: u.role === 'admin' ? '#d32f2f' : '#444' }}>
                                        {u.role.toUpperCase()}
                                    </span>
                                </td>
                                <td style={{ padding: '15px', textAlign: 'center' }}>
                                    <button onClick={() => deleteUser(u.id)} style={{ background: '#ff4d4d', color: 'white', border: 'none', padding: '6px 12px', borderRadius: '4px', cursor: 'pointer' }}>Изтрий</button>
                                </td>
                            </tr>
                        ))}
                        </tbody>
                    </table>
                </div>
            </section>

            <section>
                <h2 style={{ borderBottom: '1px solid #444', paddingBottom: '10px' }}>📅 Модерация на събития</h2>
                <div style={{ display: 'grid', gap: '15px' }}>
                    {events.map(ev => (
                        <div key={ev.id} style={{ background: '#2a2a2a', padding: '15px', borderRadius: '8px', display: 'flex', alignItems: 'center', justifyContent: 'space-between', border: ev.status === 'cancelled' ? '1px solid #ff4d4d' : '1px solid #444' }}>
                            <div style={{ display: 'flex', alignItems: 'center', gap: '20px' }}>
                                <img src={ev.image_url || 'https://via.placeholder.com/120x80'} style={{ width: '100px', height: '60px', objectFit: 'cover', borderRadius: '4px' }} alt="" />
                                <div>
                                    <h3 style={{ margin: '0 0 5px 0' }}>{ev.title}</h3>
                                    <span style={{ color: ev.status === 'active' ? '#4caf50' : '#ff4d4d', fontSize: '0.9em' }}>{ev.status.toUpperCase()}</span>
                                </div>
                            </div>
                            {ev.status === 'active' && (
                                <button onClick={() => cancelEvent(ev.id)} style={{ background: '#f57c00', color: 'white', border: 'none', padding: '10px 20px', borderRadius: '5px', fontWeight: 'bold', cursor: 'pointer' }}>Откажи</button>
                            )}
                        </div>
                    ))}
                </div>
            </section>
        </div>
    );
}

export default AdminPanel;