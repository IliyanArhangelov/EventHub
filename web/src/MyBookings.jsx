import { useEffect, useState } from 'react';
import api from './api';

function MyBookings() {
    const [bookings, setBookings] = useState([]);
    const [loading, setLoading] = useState(true);

    // Състояние за формата за ревю
    const [reviewingEventId, setReviewingEventId] = useState(null);
    const [reviewText, setReviewText] = useState('');
    const [rating, setRating] = useState(5);

    useEffect(() => {
        loadBookings();
    }, []);

    const loadBookings = () => {
        setLoading(true);
        api.get('/my-bookings')
            .then(res => {
                // Ако сървърът върне null, ползваме [], за да не гърми map-ът
                setBookings(res.data || []);
                setLoading(false);
            })
            .catch(err => {
                console.error("Грешка при зареждане:", err);
                setLoading(false);
            });
    };

    const handleSubmitReview = async (eventId) => {
        if (!reviewText.trim()) {
            alert("Моля напишете коментар!");
            return;
        }

        try {
            await api.post('/reviews/event', {
                target_id: parseInt(eventId),
                rating: parseInt(rating),
                comment: reviewText
            });

            alert("✅ Ревюто е изпратено успешно!");

            // Чистим формата и затваряме
            setReviewingEventId(null);
            setReviewText('');
            setRating(5);
        } catch (error) {
            console.error(error);
            if (error.response && error.response.status === 400) {
                alert("Вече сте дали ревю за това събитие!");
            } else {
                alert("Грешка при изпращане на ревюто.");
            }
        }
    };

    if (loading) {
        return <div style={{ padding: 20 }}>Зареждане на билетите...</div>;
    }

    return (
        <div style={{ padding: '20px', maxWidth: '1000px', margin: '0 auto', fontFamily: 'Arial, sans-serif' }}>
            <h1 style={{ borderBottom: '2px solid #eee', paddingBottom: '10px' }}>🎫 Моите Билети</h1>

            {bookings.length === 0 ? (
                <div style={{ textAlign: 'center', marginTop: '50px', color: '#666' }}>
                    <h3>Все още нямате закупени билети.</h3>
                    <a href="/events" style={{ color: 'blue', textDecoration: 'underline' }}>Разгледай събитията тук</a>
                </div>
            ) : (
                <table style={{ width: '100%', borderCollapse: 'collapse', marginTop: 20, boxShadow: '0 2px 8px rgba(0,0,0,0.1)' }}>
                    <thead>
                    <tr style={{ background: '#f8f9fa', textAlign: 'left', borderBottom: '2px solid #dee2e6' }}>
                        <th style={thStyle}>Събитие</th>
                        <th style={thStyle}>Детайли за билета</th>
                        <th style={thStyle}>Статус</th>
                        <th style={thStyle}>Действия</th>
                    </tr>
                    </thead>
                    <tbody>
                    {bookings.map((b) => (
                        <tr key={b.id} style={{ borderBottom: '1px solid #eee' }}>
                            {/* КОЛОНА 1: СЪБИТИЕ */}
                            <td style={tdStyle}>
                                <div style={{ display: 'flex', alignItems: 'center', gap: '15px' }}>
                                    {/* Снимка (ако има) */}
                                    {b.event?.image_url ? (
                                        <img
                                            src={b.event.image_url}
                                            alt="Event"
                                            style={{ width: '60px', height: '60px', objectFit: 'cover', borderRadius: '4px' }}
                                        />
                                    ) : (
                                        <div style={{ width: '60px', height: '60px', background: '#ddd', borderRadius: '4px' }}></div>
                                    )}

                                    <div>
                                        <div style={{ fontWeight: 'bold', fontSize: '16px' }}>
                                            {b.event?.title || "Неизвестно събитие"}
                                        </div>
                                        <div style={{ color: '#666', fontSize: '13px' }}>
                                            📅 {b.event?.start_time ? new Date(b.event.start_time).toLocaleDateString() : "-"}
                                        </div>
                                    </div>
                                </div>
                            </td>

                            {/* КОЛОНА 2: БИЛЕТ */}
                            <td style={tdStyle}>
                                <div style={{ fontWeight: 'bold' }}>{b.ticket_type?.name || "Standard"}</div>
                                <div>Количество: <strong>x{b.quantity}</strong></div>
                                <div style={{ fontSize: '12px', color: '#888' }}>
                                    Поръчка #{b.id}
                                </div>
                            </td>

                            {/* КОЛОНА 3: СТАТУС */}
                            <td style={tdStyle}>
                                    <span style={{
                                        padding: '5px 10px',
                                        borderRadius: '15px',
                                        background: '#d4edda',
                                        color: '#155724',
                                        fontSize: '12px',
                                        fontWeight: 'bold'
                                    }}>
                                        ✅ ПЛАТЕН
                                    </span>
                            </td>

                            {/* КОЛОНА 4: ДЕЙСТВИЯ (РЕВЮ) */}
                            <td style={{ ...tdStyle, width: '300px' }}>
                                {reviewingEventId === b.event?.id ? (
                                    // ФОРМА ЗА РЕВЮ (ако е отворена)
                                    <div style={{ background: '#fff', border: '1px solid #ccc', padding: '10px', borderRadius: '5px' }}>
                                        <label style={{ fontSize: '12px', fontWeight: 'bold' }}>Оценка:</label>
                                        <select
                                            value={rating}
                                            onChange={e => setRating(e.target.value)}
                                            style={{ width: '100%', padding: '5px', marginBottom: '5px' }}
                                        >
                                            <option value="5">⭐⭐⭐⭐⭐ (5)</option>
                                            <option value="4">⭐⭐⭐⭐ (4)</option>
                                            <option value="3">⭐⭐⭐ (3)</option>
                                            <option value="2">⭐⭐ (2)</option>
                                            <option value="1">⭐ (1)</option>
                                        </select>

                                        <textarea
                                            placeholder="Напиши коментар..."
                                            value={reviewText}
                                            onChange={e => setReviewText(e.target.value)}
                                            style={{ width: '100%', height: '50px', padding: '5px', boxSizing: 'border-box' }}
                                        />

                                        <div style={{ display: 'flex', gap: '5px', marginTop: '5px' }}>
                                            <button
                                                onClick={() => handleSubmitReview(b.event.id)}
                                                style={{ flex: 1, background: '#007bff', color: 'white', border: 'none', padding: '5px', cursor: 'pointer', borderRadius: '3px' }}
                                            >
                                                Изпрати
                                            </button>
                                            <button
                                                onClick={() => setReviewingEventId(null)}
                                                style={{ flex: 1, background: '#6c757d', color: 'white', border: 'none', padding: '5px', cursor: 'pointer', borderRadius: '3px' }}
                                            >
                                                Отказ
                                            </button>
                                        </div>
                                    </div>
                                ) : (
                                    // БУТОН ЗА ОТВАРЯНЕ
                                    <button
                                        onClick={() => setReviewingEventId(b.event?.id)}
                                        style={{
                                            background: 'orange',
                                            color: 'white',
                                            border: 'none',
                                            padding: '8px 15px',
                                            borderRadius: '4px',
                                            cursor: 'pointer',
                                            fontWeight: 'bold',
                                            boxShadow: '0 2px 2px rgba(0,0,0,0.2)'
                                        }}
                                    >
                                        ⭐ Остави Ревю
                                    </button>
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

// Стилове за таблицата
const thStyle = { padding: '15px', color: '#495057', fontWeight: 'bold' };
const tdStyle = { padding: '15px', verticalAlign: 'top' };

export default MyBookings;