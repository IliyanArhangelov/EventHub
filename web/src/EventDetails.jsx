import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import api from './api';
import BookingModal from './BookingModal';

function EventDetails() {
    const { id } = useParams();
    const navigate = useNavigate();
    const [event, setEvent] = useState(null);
    const [reviews, setReviews] = useState([]);
    const [loading, setLoading] = useState(true);
    const [showBooking, setShowBooking] = useState(false);

    const [rating, setRating] = useState(5);
    const [comment, setComment] = useState("");

    useEffect(() => {
        const fetchData = async () => {
            try {
                const [evRes, revRes] = await Promise.all([
                    api.get(`/events/detail?id=${id}`),
                    api.get(`/reviews/event?event_id=${id}`)
                ]);
                setEvent(evRes.data);
                setReviews(revRes.data || []);
            } catch (err) {
                console.error(err);
            } finally {
                setLoading(false);
            }
        };
        fetchData();
    }, [id]);

    const handleAddReview = async (e) => {
        e.preventDefault();
        try {
            await api.post('/reviews/event', {
                target_id: parseInt(id),
                rating: parseInt(rating),
                comment: comment
            });
            const res = await api.get(`/reviews/event?event_id=${id}`);
            setReviews(res.data || []);
            setComment("");
            alert("Ревюто е добавено!");
        } catch (err) {
            alert("Вече сте дали ревю или не сте логнати.");
        }
    };

    if (loading) return <div style={{color: 'white', padding: 20}}>Зареждане...</div>;
    if (!event) return <div style={{color: 'white', padding: 20}}>Събитието не е намерено.</div>;

    return (
        <div style={{ padding: '20px', color: 'white', maxWidth: '900px', margin: '0 auto' }}>
            <button onClick={() => navigate(-1)} style={{ marginBottom: 20, background: '#444', color: 'white' }}>← Назад</button>

            <div style={{ display: 'flex', gap: '30px', background: '#2a2a2a', padding: '30px', borderRadius: '15px' }}>
                <img src={event.image_url || 'https://via.placeholder.com/400x250'} style={{ width: '400px', borderRadius: '10px' }} alt={event.title} />
                <div>
                    <h1>{event.title}</h1>
                    <p style={{ fontSize: '1.2em', color: '#ccc' }}>{event.description}</p>
                    <p>📍 {event.location.name} ({event.location.address})</p>
                    <p>📅 {new Date(event.start_time).toLocaleString('bg-BG')}</p>
                    <button
                        onClick={() => setShowBooking(true)}
                        style={{ padding: '15px 30px', background: '#28a745', color: 'white', border: 'none', borderRadius: '8px', fontSize: '1.1em', fontWeight: 'bold' }}
                    >
                        Купи Билет
                    </button>
                </div>
            </div>

            {showBooking && <BookingModal event={event} onClose={() => setShowBooking(false)} />}

            <div style={{ marginTop: '40px' }}>
                <h2>💬 Коментари и Оценки</h2>

                <form onSubmit={handleAddReview} style={{ background: '#333', padding: '20px', borderRadius: '10px', marginBottom: '30px' }}>
                    <h3>Остави ревю</h3>
                    <select value={rating} onChange={e => setRating(e.target.value)} style={{ padding: '10px', width: '100%', marginBottom: '10px' }}>
                        {[5,4,3,2,1].map(n => <option key={n} value={n}>{n} звезди</option>)}
                    </select>
                    <textarea
                        value={comment}
                        onChange={e => setComment(e.target.value)}
                        placeholder="Твоят коментар..."
                        style={{ width: '100%', height: '80px', padding: '10px', marginBottom: '10px', boxSizing: 'border-box' }}
                        required
                    />
                    <button type="submit" style={{ width: '100%', background: '#ffc107', color: 'black', fontWeight: 'bold' }}>Изпрати</button>
                </form>

                <div style={{ display: 'flex', flexDirection: 'column', gap: '15px' }}>
                    {reviews.length === 0 ? <p>Все още няма коментари.</p> : reviews.map(r => (
                        <div key={r.id} style={{ background: '#2a2a2a', padding: '15px', borderRadius: '8px', borderLeft: '4px solid #ffc107' }}>
                            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '5px' }}>
                                <span style={{ fontWeight: 'bold', color: '#4caf50' }}>{r.user_email}</span>
                                <span style={{ color: '#ffc107' }}>{"⭐".repeat(r.rating)}</span>
                            </div>
                            <p style={{ margin: 0 }}>{r.comment}</p>
                            <small style={{ color: '#666' }}>{new Date(r.created_at).toLocaleDateString()}</small>
                        </div>
                    ))}
                </div>
            </div>
        </div>
    );
}

export default EventDetails;