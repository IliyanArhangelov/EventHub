import { useEffect, useState, useRef } from 'react';
import api from './api';
import BookingModal from './BookingModal';

function EventList() {
    const [events, setEvents] = useState([]);
    const [selectedEvent, setSelectedEvent] = useState(null);
    const [searchTerm, setSearchTerm] = useState("");

    const [reviews, setReviews] = useState([]);
    const [showReviewsFor, setShowReviewsFor] = useState(null);
    const [loadingReviews, setLoadingReviews] = useState(false);

    const searchTermRef = useRef("");

    useEffect(() => {
        searchTermRef.current = searchTerm;
    }, [searchTerm]);

    const loadEvents = () => {
        const query = searchTermRef.current;
        const url = query ? `/events?q=${query}` : '/events';

        api.get(url)
            .then(res => setEvents(res.data || []))
            .catch(err => console.error(err));
    };

    useEffect(() => {
        loadEvents();
    }, [searchTerm]);

    useEffect(() => {
        const ws = new WebSocket("ws://localhost:8080/ws");

        ws.onopen = () => {
            console.log("WebSocket Connected");
        };

        ws.onmessage = (event) => {
            const message = JSON.parse(event.data);
            if (message.type === "ticket_update") {
                loadEvents();
            }
        };

        return () => {
            if (ws.readyState === 1) {
                ws.close();
            }
        };
    }, []);

    const handleShowReviews = async (eventId) => {
        if (showReviewsFor === eventId) {
            setShowReviewsFor(null);
            return;
        }

        setShowReviewsFor(eventId);
        setLoadingReviews(true);
        setReviews([]);

        try {
            const res = await api.get(`/reviews/event?event_id=${eventId}`);
            setReviews(res.data || []);
        } catch (error) {
            console.error(error);
        } finally {
            setLoadingReviews(false);
        }
    };

    const renderStars = (rating) => {
        return "⭐".repeat(rating);
    };

    const getTotalTickets = (tickets) => {
        if (!tickets) return 0;
        return tickets.reduce((acc, t) => acc + (t.quantity - t.sold_quantity), 0);
    };

    return (
        <div style={{ padding: 20 }}>
            <div style={{display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20}}>
                <h1 style={{margin: 0, color: 'white'}}>Предстоящи Събития</h1>

                <input
                    type="text"
                    placeholder="🔍 Търси събитие..."
                    value={searchTerm}
                    onChange={(e) => setSearchTerm(e.target.value)}
                    style={{
                        padding: '10px',
                        width: '300px',
                        borderRadius: '5px',
                        border: '1px solid #555',
                        background: '#333',
                        color: 'white'
                    }}
                />
            </div>

            {selectedEvent && (
                <BookingModal
                    event={selectedEvent}
                    onClose={() => {
                        setSelectedEvent(null);
                        loadEvents();
                    }}
                />
            )}

            <div style={{ display: 'flex', flexWrap: 'wrap', gap: '20px' }}>
                {events.map(ev => (
                    <div key={ev.id} style={{
                        border: '1px solid #444', borderRadius: '8px', width: '350px',
                        overflow: 'hidden', boxShadow: '0 4px 8px rgba(0,0,0,0.3)', background: '#2a2a2a',
                        display: 'flex', flexDirection: 'column'
                    }}>
                        <div style={{ height: '200px', background: '#333' }}>
                            {ev.image_url ? (
                                <img src={ev.image_url} alt={ev.title} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                            ) : (
                                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%', color: '#888' }}>Без снимка</div>
                            )}
                        </div>

                        <div style={{ padding: '15px', color: 'white', flex: 1 }}>
                            <h3 style={{marginTop: 0}}>{ev.title}</h3>
                            <p style={{ color: '#aaa', fontSize: '0.9em' }}>{ev.description}</p>
                            <p>📍 {ev.location.name}</p>
                            <p>📅 {new Date(ev.start_time).toLocaleDateString('bg-BG')} {new Date(ev.start_time).toLocaleTimeString('bg-BG', {hour: '2-digit', minute:'2-digit'})}</p>

                            <p style={{color: '#4caf50', fontWeight: 'bold', fontSize: '1.1em'}}>
                                🎫 Свободни места: {getTotalTickets(ev.ticket_types)}
                            </p>

                            <div style={{display: 'flex', gap: '10px', marginTop: '15px'}}>
                                <button
                                    onClick={() => setSelectedEvent(ev)}
                                    style={{
                                        flex: 1, padding: '10px', background: '#28a745', color: 'white',
                                        border: 'none', cursor: 'pointer', borderRadius: '5px', fontWeight: 'bold'
                                    }}
                                >
                                    Купи Билет
                                </button>

                                <button
                                    onClick={() => handleShowReviews(ev.id)}
                                    style={{
                                        flex: 1, padding: '10px', background: '#ffc107', color: 'black',
                                        border: 'none', cursor: 'pointer', borderRadius: '5px', fontWeight: 'bold'
                                    }}
                                >
                                    ⭐ Ревюта
                                </button>
                            </div>
                        </div>

                        {showReviewsFor === ev.id && (
                            <div style={{
                                background: '#222',
                                borderTop: '1px solid #444',
                                padding: '15px',
                                maxHeight: '300px',
                                overflowY: 'auto'
                            }}>
                                <h4 style={{marginTop: 0, color: 'white', borderBottom: '1px solid #444', paddingBottom: '5px'}}>
                                    💬 Коментари
                                </h4>

                                {loadingReviews ? (
                                    <p style={{color: '#aaa'}}>Зареждане...</p>
                                ) : reviews.length === 0 ? (
                                    <p style={{color: '#aaa', fontStyle: 'italic'}}>Все още няма ревюта за това събитие.</p>
                                ) : (
                                    <div style={{display: 'flex', flexDirection: 'column', gap: '10px'}}>
                                        {reviews.map(r => (
                                            <div key={r.id} style={{background: '#333', padding: '10px', borderRadius: '5px'}}>
                                                <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '5px'}}>
                                                    <span style={{color: '#4caf50', fontWeight: 'bold', fontSize: '0.9em'}}>
                                                        {r.user_email}
                                                    </span>
                                                    <span style={{color: '#ffc107', fontSize: '0.9em'}}>
                                                        {renderStars(r.rating)}
                                                    </span>
                                                </div>
                                                <p style={{color: '#ddd', margin: 0, fontSize: '0.95em'}}>
                                                    {r.comment}
                                                </p>
                                                <div style={{textAlign: 'right', fontSize: '0.7em', color: '#777', marginTop: '5px'}}>
                                                    {new Date(r.created_at).toLocaleDateString()}
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                )}
                            </div>
                        )}
                    </div>
                ))}
            </div>
        </div>
    );
}

export default EventList;