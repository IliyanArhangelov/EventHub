import { useEffect, useState } from 'react';
import api from './api';

function AdminPanel() {
    const [users, setUsers] = useState([]);
    const [events, setEvents] = useState([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        const fetchData = async () => {
            try {
                const [usersRes, eventsRes] = await Promise.all([
                    api.get('/admin/users'),
                    api.get('/events')
                ]);
                setUsers(usersRes.data || []);
                setEvents(eventsRes.data || []);
            } catch (err) {
                console.error(err);
            } finally {
                setLoading(false);
            }
        };
        fetchData();
    }, []);

    const handleDeleteUser = async (id) => {
        if (!window.confirm("Delete?")) return;
        try {
            await api.delete(`/admin/users?id=${id}`);
            setUsers(users.filter(u => u.id !== id));
        } catch (err) {
            alert("Грешка при изтриване");
        }
    };

    const handleCancelEvent = async (id) => {
        if (!window.confirm("Сигурни ли сте, че искате да отмените това събитие?")) return;
        try {
            await api.post(`/events/cancel?id=${id}`);
            const res = await api.get('/events');
            setEvents(res.data || []);
        } catch (err) {
            alert("Грешка при отмяна");
        }
    };

    if (loading) return <div style={{ color: 'white', padding: 20 }}>Зареждане...</div>;

    return (
        <div style={{ padding: '20px', color: 'white' }}>
            <h1>🛡️ Административен Панел</h1>

            <section style={{ marginBottom: '40px' }}>
                <h2>👤 Управление на потребители</h2>
                <table style={{ width: '100%', borderCollapse: 'collapse', background: '#2a2a2a', borderRadius: '8px', overflow: 'hidden' }}>
                    <thead style={{ background: '#444' }}>
                    <tr>
                        <th style={{ padding: '12px', textAlign: 'left' }}>Email</th>
                        <th style={{ padding: '12px', textAlign: 'left' }}>Роля</th>
                        <th style={{ padding: '12px', textAlign: 'left' }}>Дата на регистрация</th>
                        <th style={{ padding: '12px', textAlign: 'center' }}>Действия</th>
                    </tr>
                    </thead>
                    <tbody>
                    {users.map(u => (
                        <tr key={u.id} style={{ borderBottom: '1px solid #333' }}>
                            <td style={{ padding: '12px' }}>{u.email}</td>
                            <td style={{ padding: '12px' }}>
                                    <span style={{
                                        padding: '4px 8px',
                                        borderRadius: '4px',
                                        background: u.role === 'admin' ? '#d32f2f' : u.role === 'organizer' ? '#1976d2' : '#388e3c',
                                        fontSize: '0.85em'
                                    }}>
                                        {u.role.toUpperCase()}
                                    </span>
                            </td>
                            <td style={{ padding: '12px' }}>{new Date(u.created_at).toLocaleDateString()}</td>
                            <td style={{ padding: '12px', textAlign: 'center' }}>
                                <button
                                    onClick={() => handleDeleteUser(u.id)}
                                    style={{ background: '#f44336', color: 'white', border: 'none', padding: '6px 12px', borderRadius: '4px', cursor: 'pointer' }}
                                >
                                    Изтрий
                                </button>
                            </td>
                        </tr>
                    ))}
                    </tbody>
                </table>
            </section>

            <section>
                <h2>📅 Модерация на събития</h2>
                <div style={{ display: 'flex', flexDirection: 'column', gap: '15px' }}>
                    {events.map(ev => (
                        <div key={ev.id} style={{
                            background: '#2a2a2a',
                            padding: '15px',
                            borderRadius: '8px',
                            display: 'flex',
                            alignItems: 'center',
                            justifyContent: 'space-between',
                            border: ev.status === 'cancelled' ? '1px solid #f44336' : '1px solid #444'
                        }}>
                            <div style={{ display: 'flex', alignItems: 'center', gap: '20px' }}>
                                <img
                                    src={ev.image_url || 'https://via.placeholder.com/100x60'}
                                    style={{ width: '100px', height: '60px', objectFit: 'cover', borderRadius: '4px' }}
                                    alt={ev.title}
                                />
                                <div>
                                    <h3 style={{ margin: '0 0 5px 0' }}>{ev.title}</h3>
                                    <p style={{ margin: 0, color: '#aaa', fontSize: '0.9em' }}>Статус: {ev.status}</p>
                                </div>
                            </div>
                            <div>
                                {ev.status === 'active' && (
                                    <button
                                        onClick={() => handleCancelEvent(ev.id)}
                                        style={{ background: '#ff9800', color: 'black', border: 'none', padding: '8px 16px', borderRadius: '4px', fontWeight: 'bold', cursor: 'pointer' }}
                                    >
                                        Откажи събитие
                                    </button>
                                )}
                            </div>
                        </div>
                    ))}
                </div>
            </section>
        </div>
    );
}

export default AdminPanel;