import { useEffect, useState } from 'react';
import api from './api';

function MyBookings() {
    const [bookings, setBookings] = useState([]);
    const [loading, setLoading] = useState(true);
    const [reviewingEventId, setReviewingEventId] = useState(null);
    const [reviewText, setReviewText] = useState('');
    const [rating, setRating] = useState(5);

    useEffect(() => { loadBookings(); }, []);

    const loadBookings = () => {
        api.get('/my-bookings').then(res => {
            setBookings(res.data || []);
            setLoading(false);
        }).catch(() => setLoading(false));
    };

    const handleCancel = async (id) => {
        if (!window.confirm("Отказвате билета?")) return;
        try {
            await api.delete(`/bookings?id=${id}`);
            setBookings(bookings.filter(b => b.id !== id));
        } catch (e) { alert("Грешка"); }
    };

    const handleSubmitReview = async (eventId) => {
        try {
            await api.post('/reviews/event', { target_id: eventId, rating: parseInt(rating), comment: reviewText });
            alert("Благодарим!");
            setReviewingEventId(null);
        } catch (e) { alert("Вече сте дали ревю"); }
    };

    if (loading) return <div style={{color: 'white', padding: 20}}>Зареждане...</div>;

    return (
        <div style={{ padding: '20px', color: 'white' }}>
            <h1>🎫 Моите Билети</h1>
            <table style={{ width: '100%', borderCollapse: 'collapse', background: '#2a2a2a', borderRadius: '10px', overflow: 'hidden' }}>
                <thead style={{ background: '#333' }}>
                <tr>
                    <th style={{padding: 15}}>Снимка</th>
                    <th style={{padding: 15}}>Събитие</th>
                    <th style={{padding: 15}}>Брой</th>
                    <th style={{padding: 15}}>Общо</th>
                    <th style={{padding: 15}}>Действия</th>
                </tr>
                </thead>
                <tbody>
                {bookings.map(b => (
                    <tr key={b.id} style={{ borderBottom: '1px solid #444' }}>
                        <td style={{padding: 15}}>
                            <img src={b.event_image || 'https://via.placeholder.com/80x50'} style={{width: 80, height: 50, objectFit: 'cover', borderRadius: 5}} />
                        </td>
                        <td style={{padding: 15}}>{b.event_title}</td>
                        <td style={{padding: 15}}>{b.quantity} бр.</td>
                        <td style={{padding: 15}}>{b.total_price} лв.</td>
                        <td style={{padding: 15}}>
                            <button onClick={() => setReviewingEventId(b.event_id)} style={{background: '#ffc107', marginRight: 10, padding: '5px 10px', borderRadius: 4, cursor: 'pointer'}}>⭐ Ревю</button>
                            <button onClick={() => handleCancel(b.id)} style={{background: '#dc3545', color: 'white', padding: '5px 10px', borderRadius: 4, cursor: 'pointer'}}>❌ Отказ</button>
                            {reviewingEventId === b.event_id && (
                                <div style={{position: 'absolute', background: '#333', padding: 15, border: '1px solid #555', zIndex: 100}}>
                                    <select value={rating} onChange={e => setRating(e.target.value)} style={{display: 'block', width: '100%', marginBottom: 10}}>
                                        {[5,4,3,2,1].map(n => <option key={n} value={n}>{n} звезди</option>)}
                                    </select>
                                    <textarea value={reviewText} onChange={e => setReviewText(e.target.value)} style={{width: 200, height: 50}} />
                                    <button onClick={() => handleSubmitReview(b.event_id)} style={{display: 'block', width: '100%', background: 'green', color: 'white', marginTop: 10}}>Прати</button>
                                </div>
                            )}
                        </td>
                    </tr>
                ))}
                </tbody>
            </table>
        </div>
    );
}

export default MyBookings;