import { useState } from 'react';
import api from './api';

function BookingModal({ event, onClose }) {
    const [selectedTicketId, setSelectedTicketId] = useState('');
    const [quantity, setQuantity] = useState(1);

    const handleBuy = async () => {
        if (!selectedTicketId) {
            alert("Моля изберете вид билет!");
            return;
        }

        try {
            // Изпращаме заявката към Go backend-a
            await api.post('/bookings', {
                event_id: event.id,
                ticket_type_id: parseInt(selectedTicketId),
                quantity: parseInt(quantity)
            });

            alert("Успешна резервация! Честито!");
            onClose(); // Затваряме прозореца
        } catch (error) {
            console.error(error);
            alert("Грешка при покупка! (Провери дали си логнат)");
        }
    };

    // Ако събитието няма дефинирани билети
    if (!event.ticket_types || event.ticket_types.length === 0) {
        return (
            <div style={modalStyles.overlay}>
                <div style={modalStyles.content}>
                    <h3>{event.title}</h3>
                    <p>За това събитие все още няма билети в продажба.</p>
                    <button onClick={onClose}>Затвори</button>
                </div>
            </div>
        );
    }

    return (
        <div style={modalStyles.overlay}>
            <div style={modalStyles.content}>
                <h2 style={{marginTop: 0}}>Купи Билет: {event.title}</h2>

                <label style={{display: 'block', marginBottom: 10}}>
                    Вид билет:
                    <select
                        style={{width: '100%', padding: 8, marginTop: 5}}
                        value={selectedTicketId}
                        onChange={e => setSelectedTicketId(e.target.value)}
                    >
                        <option value="">-- Избери --</option>
                        {event.ticket_types.map(t => (
                            <option key={t.id} value={t.id}>
                                {t.name} - {t.price} лв. (Остават: {t.quantity - t.sold_quantity})
                            </option>
                        ))}
                    </select>
                </label>

                <label style={{display: 'block', marginBottom: 20}}>
                    Количество:
                    <input
                        type="number"
                        min="1"
                        max="10"
                        value={quantity}
                        onChange={e => setQuantity(e.target.value)}
                        style={{width: '100%', padding: 8, marginTop: 5}}
                    />
                </label>

                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                    <button onClick={onClose} style={{background: '#ccc', border: 'none', padding: 10, cursor: 'pointer'}}>
                        Отказ
                    </button>
                    <button onClick={handleBuy} style={{background: 'green', color: 'white', border: 'none', padding: 10, cursor: 'pointer'}}>
                        ПОТВЪРДИ ПЛАЩАНЕТО
                    </button>
                </div>
            </div>
        </div>
    );
}

// Малко CSS стилове директно в JS за по-лесно
const modalStyles = {
    overlay: {
        position: 'fixed',
        top: 0, left: 0, right: 0, bottom: 0,
        backgroundColor: 'rgba(0,0,0,0.7)', // Тъмен фон
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        zIndex: 1000
    },
    content: {
        backgroundColor: 'white',
        padding: 20,
        borderRadius: 8,
        width: '400px',
        boxShadow: '0 4px 10px rgba(0,0,0,0.3)'
    }
};

export default BookingModal;