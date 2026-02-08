import { useState } from 'react';
import api from './api';

function BookingModal({ event, onClose }) {
    const [selectedTicketId, setSelectedTicketId] = useState('');
    const [quantity, setQuantity] = useState(1);
    const [status, setStatus] = useState('idle');

    const selectedTicket = event.ticket_types?.find(t => t.id === parseInt(selectedTicketId));
    const totalPrice = selectedTicket ? selectedTicket.price * quantity : 0;

    const handleBuy = async () => {
        if (!selectedTicketId) return alert("Избери билет!");
        setStatus('loading');
        try {
            await api.post('/bookings', {
                event_id: event.id,
                ticket_type_id: parseInt(selectedTicketId),
                quantity: parseInt(quantity)
            });
            setStatus('success');
            setTimeout(onClose, 2000);
        } catch (error) {
            setStatus('error');
            setTimeout(() => setStatus('idle'), 3000);
        }
    };

    return (
        <div style={modalStyles.overlay}>
            <div style={modalStyles.content}>
                {status === 'success' ? (
                    <div style={{ textAlign: 'center', padding: '40px' }}>
                        <div style={{ fontSize: '50px' }}>✅</div>
                        <h2 style={{ color: '#4caf50' }}>Резервацията е успешна!</h2>
                    </div>
                ) : (
                    <>
                        <h2 style={modalStyles.title}>🎟️ Купи Билет</h2>
                        <p style={{ color: '#4caf50', fontWeight: 'bold' }}>{event.title}</p>
                        <label style={modalStyles.label}>Вид билет:
                            <select style={modalStyles.input} value={selectedTicketId} onChange={e => setSelectedTicketId(e.target.value)}>
                                <option value="">-- Избери билет --</option>
                                {event.ticket_types?.map(t => (
                                    <option key={t.id} value={t.id}>{t.name} - {t.price} лв.</option>
                                ))}
                            </select>
                        </label>
                        <label style={modalStyles.label}>Брой:
                            <input type="number" min="1" max="10" value={quantity} onChange={e => setQuantity(e.target.value)} style={modalStyles.input} />
                        </label>
                        {totalPrice > 0 && <div style={{ textAlign: 'right', color: '#ffc107', fontSize: '1.2em' }}>Общо: {totalPrice.toFixed(2)} лв.</div>}
                        <div style={modalStyles.buttonContainer}>
                            <button onClick={onClose} style={modalStyles.cancelButton}>Отказ</button>
                            <button onClick={handleBuy} style={modalStyles.confirmButton} disabled={status === 'loading'}>
                                {status === 'loading' ? 'ОБРАБОТКА...' : 'ПОТВЪРДИ'}
                            </button>
                        </div>
                    </>
                )}
            </div>
        </div>
    );
}

const modalStyles = {
    overlay: { position: 'fixed', top: 0, left: 0, right: 0, bottom: 0, backgroundColor: 'rgba(0,0,0,0.85)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 1000, backdropFilter: 'blur(5px)' },
    content: { backgroundColor: '#2a2a2a', padding: '30px', borderRadius: '12px', width: '450px', border: '1px solid #444', color: '#fff' },
    title: { marginTop: 0, borderBottom: '1px solid #444', paddingBottom: '10px' },
    label: { display: 'block', marginBottom: '15px', color: '#ccc' },
    input: { width: '100%', padding: '12px', marginTop: '8px', backgroundColor: '#333', border: '1px solid #555', borderRadius: '6px', color: '#fff' },
    buttonContainer: { display: 'flex', gap: '15px', marginTop: '25px' },
    confirmButton: { flex: 2, background: '#28a745', color: 'white', border: 'none', padding: '12px', borderRadius: '6px', fontWeight: 'bold', cursor: 'pointer' },
    cancelButton: { flex: 1, background: '#444', color: '#ccc', border: 'none', padding: '12px', borderRadius: '6px', cursor: 'pointer' }
};

export default BookingModal;