import { useEffect, useState } from 'react';
import api from './api';

function MyBookings() {
    const [bookings, setBookings] = useState([]);
    const [loading, setLoading] = useState(true);
    const [reviewingEventId, setReviewingEventId] = useState(null);
    const [reviewText, setReviewText] = useState('');
    const [rating, setRating] = useState(5);

    useEffect(() => {
        loadBookings();
    }, []);

    const loadBookings = () => {
        api.get('/my-bookings')
            .then(res => {
                setBookings(Array.isArray(res.data) ? res.data : []);
                setLoading(false);
            })
            .catch(() => {
                setBookings([]);
                setLoading(false);
            });
    };

    const handleCancel = async (id) => {
        if (!window.confirm("Отказвате билета?")) return;
        try {
            await api.delete(`/bookings?id=${id}`);
            setBookings(prev => prev.filter(b => b.id !== id));
        } catch (e) {
            alert("Грешка при анулиране");
        }
    };

    const handleSubmitReview = async (eventId) => {
        try {
            await api.post('/reviews/event', {
                target_id: eventId,
                rating: parseInt(rating),
                comment: reviewText
            });
            alert("Благодарим за вашето мнение!");
            setReviewingEventId(null);
            setReviewText('');
        } catch (e) {
            alert("Грешка при изпращане на ревюто. Вече сте дали ревю за това събитие.");
        }
    };

    if (loading) return <div style={{color: 'white', padding: 20, textAlign: 'center'}}>Зареждане на билетите...</div>;

    return (
        <div style={{ padding: '20px', color: 'white' }}>
            <h1>🎫 Моите Билети</h1>

            {bookings.length === 0 ? (
                <div style={{ textAlign: 'center', padding: '40px', background: '#2a2a2a', borderRadius: '10px' }}>
                    <p>Все още нямате резервирани билети.</p>
                </div>
            ) : (
                <table style={{ width: '100%', borderCollapse: 'collapse', background: '#2a2a2a', borderRadius: '10px', overflow: 'hidden' }}>
                    <thead style={{ background: '#333' }}>
                    <tr>
                        <th style={{padding: 15, textAlign: 'left'}}>Снимка</th>
                        <th style={{padding: 15, textAlign: 'left'}}>Събитие</th>
                        <th style={{padding: 15, textAlign: 'left'}}>Брой</th>
                        <th style={{padding: 15, textAlign: 'left'}}>Общо</th>
                        <th style={{padding: 15, textAlign: 'center'}}>Действия</th>
                    </tr>
                    </thead>
                    <tbody>
                    {bookings.map(b => (
                        <tr key={b.id} style={{ borderBottom: '1px solid #444' }}>
                            <td style={{padding: 15}}>
                                <img
                                    src={b.event_image || 'https://via.placeholder.com/80x50'}
                                    style={{width: 80, height: 50, objectFit: 'cover', borderRadius: 5}}
                                    alt=""
                                />
                            </td>
                            <td style={{padding: 15}}>
                                <div style={{fontWeight: 'bold'}}>{b.event_title}</div>
                                <div style={{fontSize: '0.8em', color: '#aaa'}}>{b.ticket_type_name}</div>
                            </td>
                            <td style={{padding: 15}}>{b.quantity} бр.</td>
                            <td style={{padding: 15}}>{b.total_price.toFixed(2)} лв.</td>
                            <td style={{padding: 15, textAlign: 'center', position: 'relative'}}>
                                <button
                                    onClick={() => setReviewingEventId(b.event_id)}
                                    style={{background: '#ffc107', color: 'black', border: 'none', marginRight: 10, padding: '8px 15px', borderRadius: 4, cursor: 'pointer', fontWeight: 'bold'}}
                                >
                                    ⭐ Ревю
                                </button>
                                <button
                                    onClick={() => handleCancel(b.id)}
                                    style={{background: '#dc3545', color: 'white', border: 'none', padding: '8px 15px', borderRadius: 4, cursor: 'pointer'}}
                                >
                                    ❌ Отказ
                                </button>

                                {reviewingEventId === b.event_id && (
                                    <div style={{
                                        position: 'absolute', right: '15px', top: '60px',
                                        background: '#333', padding: 20, border: '1px solid #555',
                                        zIndex: 100, borderRadius: '8px', boxShadow: '0 4px 15px rgba(0,0,0,0.5)',
                                        width: '250px'
                                    }}>
                                        <h4 style={{marginTop: 0}}>Остави оценка</h4>
                                        <select
                                            value={rating}
                                            onChange={e => setRating(e.target.value)}
                                            style={{display: 'block', width: '100%', marginBottom: 10, padding: 8, background: '#444', color: 'white', border: '1px solid #666'}}
                                        >
                                            {[5,4,3,2,1].map(n => <option key={n} value={n}>{n} звезди</option>)}
                                        </select>
                                        <textarea
                                            value={reviewText}
                                            onChange={e => setReviewText(e.target.value)}
                                            placeholder="Твоят коментар..."
                                            style={{width: '100%', height: '80px', padding: 10, background: '#444', color: 'white', border: '1px solid #666', boxSizing: 'border-box'}}
                                        />
                                        <div style={{display: 'flex', gap: 10, marginTop: 10}}>
                                            <button
                                                onClick={() => handleSubmitReview(b.event_id)}
                                                style={{flex: 1, background: '#28a745', color: 'white', border: 'none', padding: 8, borderRadius: 4, cursor: 'pointer'}}
                                            >
                                                Прати
                                            </button>
                                            <button
                                                onClick={() => setReviewingEventId(null)}
                                                style={{flex: 1, background: '#666', color: 'white', border: 'none', padding: 8, borderRadius: 4, cursor: 'pointer'}}
                                            >
                                                Затвори
                                            </button>
                                        </div>
                                    </div>
                                )}
                            </td>
                        </tr>
                    ))}
                    </tbody>
                </table>
            )}
        </div>
    );
}

export default MyBookings;